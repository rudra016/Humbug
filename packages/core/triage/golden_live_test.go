//go:build golden

// The triage golden set against a real model: make golden-triage. Needs the
// key for the family in the environment. Picks HUMBUG_GOLDEN_MODEL
// ("openai/gpt-4.1-mini"), else the first family with a key. Runs every case
// HUMBUG_GOLDEN_RUNS times (default 1).
package triage

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rudra016/humbug/packages/core/llm"
)

var goldenDefaults = []struct {
	family llm.Family
	env    string
	model  string
}{
	{llm.OpenAI, "OPENAI_API_KEY", "gpt-4.1-mini"},
	{llm.Groq, "GROQ_API_KEY", "openai/gpt-oss-120b"},
	{llm.Gemini, "GEMINI_API_KEY", "gemini-3.5-flash-lite"},
	{llm.Anthropic, "ANTHROPIC_API_KEY", llm.DefaultAnthropicModel},
}

func goldenModel(t *testing.T) llm.Model {
	want := os.Getenv("HUMBUG_GOLDEN_MODEL")
	for _, d := range goldenDefaults {
		family, model, _ := strings.Cut(want, "/")
		if want != "" && llm.Family(family) != d.family {
			continue
		}
		if model == "" {
			model = d.model
		}
		key := os.Getenv(d.env)
		if key == "" {
			if want != "" {
				t.Fatalf("HUMBUG_GOLDEN_MODEL=%s needs %s", want, d.env)
			}
			continue
		}
		m, err := llm.New(llm.Config{Family: d.family, Model: model, APIKey: key, Timeout: 3 * time.Minute, MaxRetries: 8})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	t.Skip("no model: set HUMBUG_GOLDEN_MODEL and its key, or one of OPENAI_API_KEY, GROQ_API_KEY, GEMINI_API_KEY, ANTHROPIC_API_KEY")
	return nil
}

func TestGoldenTriage(t *testing.T) {
	m := goldenModel(t)
	cases := loadGolden(t)
	runs := 1
	if n, err := strconv.Atoi(os.Getenv("HUMBUG_GOLDEN_RUNS")); err == nil && n > 0 {
		runs = n
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	type result struct {
		score GoldenScore
		res   *Result
		err   error
	}
	results := make([][]result, len(cases))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)
	for i, c := range cases {
		results[i] = make([]result, runs)
		for r := range runs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				res, err := Triage(ctx, m, c.Input)
				out := result{res: res, err: err}
				if err == nil {
					out.score = scoreGolden(c, res.Issues)
				}
				results[i][r] = out
			}()
		}
	}
	wg.Wait()

	var b strings.Builder
	fmt.Fprintf(&b, "\n%s/%s, %s, %d run(s) per case\n\n", m.Family(), m.Name(), PromptVersion, runs)
	var passed, total, found, wanted, causes, matches, extra, split, merged, dropped int
	var in, outTok int64
	for i, c := range cases {
		for r, res := range results[i] {
			total++
			if res.err != nil {
				fmt.Fprintf(&b, "%-26s run %d  ERROR %v\n", c.Name, r+1, res.err)
				continue
			}
			s := res.score
			found, wanted, causes, matches = found+s.Found, wanted+s.Wanted, causes+s.CauseRight, matches+s.MatchRight
			extra, split, merged, dropped = extra+s.Extra, split+s.Split, merged+s.Merged, dropped+res.res.Dropped
			in, outTok = in+res.res.Usage.InputTokens, outTok+res.res.Usage.OutputTokens
			mark := "ok"
			if s.Pass() {
				passed++
			} else {
				mark = strings.Join(s.Problems, "; ")
			}
			fmt.Fprintf(&b, "%-26s run %d  found %d/%d  cause %d  match %d  issues %d  dropped quotes %d  %s\n",
				c.Name, r+1, s.Found, s.Wanted, s.CauseRight, s.MatchRight, len(res.res.Issues), res.res.Dropped, mark)
			for j, is := range res.res.Issues {
				var at []string
				for _, e := range is.Evidence {
					at = append(at, fmt.Sprintf("%s/%d/%d", e.Persona, e.Repeat, e.Turn))
				}
				fmt.Fprintf(&b, "    %-16s [%s, %s, match %q] %s  (%s)\n", s.AssignedByIssue[j], is.Severity, is.Cause, is.Match, is.Title, strings.Join(at, " "))
			}
		}
	}
	fmt.Fprintf(&b, "\n%d/%d cases clean · found %d/%d · cause %d/%d · match %d/%d · extra %d · split %d · merged %d · dropped quotes %d · %d in / %d out tokens\n",
		passed, total, found, wanted, causes, found, matches, found, extra, split, merged, dropped, in, outTok)
	t.Log(b.String())
	if passed < total {
		t.Errorf("%d of %d golden runs not clean", total-passed, total)
	}
}
