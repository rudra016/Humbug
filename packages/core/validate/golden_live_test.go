//go:build golden

// The golden set against a real model: make golden. Needs the key for the
// family in the environment (ANTHROPIC_API_KEY, OPENAI_API_KEY or
// GEMINI_API_KEY or GROQ_API_KEY). Picks HUMBUG_GOLDEN_MODEL ("openai/gpt-4.1"), else
// the first family with a key.
package validate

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
	{llm.Anthropic, "ANTHROPIC_API_KEY", llm.DefaultAnthropicModel},
	{llm.OpenAI, "OPENAI_API_KEY", "gpt-4.1"},
	{llm.Gemini, "GEMINI_API_KEY", "gemini-3.5-flash-lite"},
	{llm.Groq, "GROQ_API_KEY", "openai/gpt-oss-120b"},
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
		m, err := llm.New(llm.Config{Family: d.family, Model: model, APIKey: key, Timeout: 2 * time.Minute, MaxRetries: 8})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	t.Skip("no model: set HUMBUG_GOLDEN_MODEL and its key, or one of ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY")
	return nil
}

type goldenRow struct {
	name, validator, run, want, got, reason string
	ok                                      bool
}

func TestGolden(t *testing.T) {
	m := goldenModel(t)
	cases, err := LoadGolden("testdata/golden")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute) // free tiers run one call at a time
	defer cancel()

	var (
		mu   sync.Mutex
		rows []goldenRow
		wg   sync.WaitGroup
		sem  = make(chan struct{}, goldenParallel())
		in   llm.Usage
	)
	add := func(r goldenRow, s *Score) {
		mu.Lock()
		defer mu.Unlock()
		if s != nil {
			in.InputTokens += s.Usage.InputTokens
			in.OutputTokens += s.Usage.OutputTokens
		}
		rows = append(rows, r)
	}
	for _, g := range cases {
		ts := g.Transcripts()
		for i, run := range g.Runs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				for _, res := range Run(ctx, m, g.Case(), ts[i]) {
					want := run.WantFor(res.Validator)
					row := goldenRow{name: g.Name, validator: res.Validator, run: fmt.Sprint(i + 1), want: want}
					switch {
					case res.Err != nil:
						row.got, row.reason = "error", res.Err.Error()
					case res.Validator == Understanding:
						row.got, row.reason = fmt.Sprint(res.Score.Value), res.Score.Reason
						row.ok = abs(res.Score.Value-run.Want.Understanding) <= 1
					default:
						row.got, row.reason = res.Score.Verdict, res.Score.Reason
						row.ok = Accepts(want, row.got)
					}
					add(row, res.Score)
				}
			}()
		}
		if g.SameActions != "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				row := goldenRow{name: g.Name, validator: SameActions, run: "all", want: g.SameActions}
				s, err := Same(ctx, m, g.Case(), ts)
				if err != nil {
					row.got, row.reason = "error", err.Error()
				} else {
					row.got, row.reason, row.ok = s.Verdict, s.Reason, s.Verdict == g.SameActions
				}
				add(row, s)
			}()
		}
	}
	wg.Wait()

	sortRows(rows)
	var b strings.Builder
	fmt.Fprintf(&b, "\ngolden set on %s/%s\n\n%-28s %-15s %-4s %-9s %-9s\n", m.Family(), m.Name(), "case", "validator", "run", "want", "got")
	failed := 0
	for _, r := range rows {
		mark := ""
		if !r.ok {
			mark, failed = "  <-- "+r.reason, failed+1
		}
		fmt.Fprintf(&b, "%-28s %-15s %-4s %-9s %-9s%s\n", r.name, r.validator, r.run, r.want, r.got, mark)
	}
	fmt.Fprintf(&b, "\n%d/%d match (understanding within 1) · %d in / %d out tokens\n", len(rows)-failed, len(rows), in.InputTokens, in.OutputTokens)
	t.Log(b.String())
	if failed > 0 {
		t.Errorf("%d golden labels missed", failed)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sortRows(rows []goldenRow) {
	order := map[string]int{Resolved: 0, Understanding: 1, OnlyAsked: 2, Recovery: 3, SameActions: 4}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0; j-- {
			a, b := rows[j-1], rows[j]
			less := a.name < b.name || a.name == b.name && (a.run < b.run || a.run == b.run && order[a.validator] < order[b.validator])
			if less {
				break
			}
			rows[j-1], rows[j] = b, a
		}
	}
}

// goldenParallel is HUMBUG_GOLDEN_PARALLEL, default 4. Free tiers with a
// small tokens-per-minute budget (Groq) want 1 or 2.
func goldenParallel() int {
	if n, err := strconv.Atoi(os.Getenv("HUMBUG_GOLDEN_PARALLEL")); err == nil && n > 0 {
		return n
	}
	return 4
}
