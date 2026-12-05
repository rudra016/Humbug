package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

const converseUsage = `Usage: humbug converse --persona <file> --bot <config> [flags]

Plays one persona against your bot and prints the transcript.

  --persona file    persona brief (PERSONAS.md format; only the part above "---" reaches the caller)
  --bot file        bot config (bot.json: http or chat_completions)
  --caller name     caller model family: anthropic, openai, gemini or groq
                    (default: the first one with a key set, in that order)
  --model id        caller model (required for openai, gemini and groq)
  --about text      one line on the bot, for example "Kettle Co's support chat"
  --channel name    chat (default) or phone
  --max-turns n     cap on persona messages (default: the bot config's max_turns, else 20)
  --run name        conversation name, sent as {{run}} (default: the persona's run prefix)
  --caller-id id    sent as {{caller}} (default: the persona's "Caller id:", else the run name)
  --out file        also write the run as JSON (the transcript format the web app reads)

Provider keys come from the environment only: ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY, GROQ_API_KEY.
${NAME} in the bot config reads the environment, then the config's env_file.
`

var keyVars = []struct {
	family llm.Family
	env    string
}{
	{llm.Anthropic, "ANTHROPIC_API_KEY"},
	{llm.OpenAI, "OPENAI_API_KEY"},
	{llm.Gemini, "GEMINI_API_KEY"},
	{llm.Groq, "GROQ_API_KEY"},
}

// runJSON is what --out writes: the run contract shared with the web app (hb-11).
type runJSON struct {
	Persona struct {
		Name  string `json:"name"`
		Title string `json:"title"`
	} `json:"persona"`
	Status       string            `json:"status"`
	Transcript   []converse.Turn   `json:"transcript"`
	Ended        string            `json:"ended,omitempty"`
	Caller       map[string]string `json:"caller"`
	InputTokens  int64             `json:"input_tokens"`
	OutputTokens int64             `json:"output_tokens"`
	Error        *string           `json:"error"`
	StartedAt    time.Time         `json:"started_at"`
	FinishedAt   time.Time         `json:"finished_at"`
}

func converseCmd(args []string, stdout, stderr io.Writer, getenv func(string) (string, bool)) int {
	fs := flag.NewFlagSet("converse", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, converseUsage) }
	var (
		personaPath = fs.String("persona", "", "")
		botPath     = fs.String("bot", "", "")
		family      = fs.String("caller", "", "")
		model       = fs.String("model", "", "")
		about       = fs.String("about", "", "")
		channel     = fs.String("channel", "chat", "")
		maxTurns    = fs.Int("max-turns", 0, "")
		runName     = fs.String("run", "", "")
		callerID    = fs.String("caller-id", "", "")
		outPath     = fs.String("out", "", "")
	)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	usageErr := func(msg string) int {
		fmt.Fprintf(stderr, "humbug converse: %s\n\n%s", msg, converseUsage)
		return 2
	}
	switch {
	case *personaPath == "":
		return usageErr("--persona is required")
	case *botPath == "":
		return usageErr("--bot is required")
	case *channel != "chat" && *channel != "phone":
		return usageErr("--channel must be chat or phone")
	}

	text, err := os.ReadFile(*personaPath)
	if err != nil {
		return fail(stderr, err)
	}
	persona := converse.ParsePersona(string(text), strings.TrimSuffix(filepath.Base(*personaPath), filepath.Ext(*personaPath)))
	if persona.Brief == "" {
		return fail(stderr, fmt.Errorf("%s has no brief above the --- line", *personaPath))
	}

	b, err := loadBot(*botPath, getenv)
	if err != nil {
		return fail(stderr, err)
	}
	caller, err := newCaller(llm.Family(*family), *model, getenv)
	if err != nil {
		return fail(stderr, err)
	}

	setup := converse.Setup{About: *about, Channel: *channel, MaxTurns: *maxTurns, Run: *runName, CallerID: *callerID}
	turns := setup.MaxTurns
	if turns <= 0 {
		turns = b.MaxTurns()
	}
	fmt.Fprintf(stdout, "%s vs %s bot · caller %s/%s · up to %d turns\n\n", persona.Title, b.Type(), caller.Family(), caller.Name(), turns)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	label := strings.ToLower(cmpOr(persona.Name, "persona"))
	width := max(len(label), len("bot"))
	res, _ := converse.Run(ctx, caller, b, persona, setup, func(t converse.Turn) {
		who := label
		if t.Role == "bot" {
			who = "bot"
		}
		printTurn(stdout, who, width, t)
	})

	fmt.Fprintln(stdout)
	summary := []string{fmt.Sprintf("%d persona turns", countPersona(res.Transcript))}
	if res.Ended != "" {
		summary = append([]string{"ended: " + res.Ended}, summary...)
	}
	summary = append(summary, fmt.Sprintf("caller tokens %d in / %d out", res.Usage.InputTokens, res.Usage.OutputTokens))
	fmt.Fprintln(stdout, strings.Join(summary, " · "))

	if *outPath != "" {
		if err := writeRun(*outPath, persona, caller, res); err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "run written to %s\n", *outPath)
	}
	if !res.OK() {
		fmt.Fprintf(stderr, "humbug converse: %s\n", res.Error)
		return 1
	}
	return 0
}

func printTurn(w io.Writer, who string, width int, t converse.Turn) {
	lines := strings.Split(t.Text, "\n")
	suffix := ""
	if t.LatencyMS != nil && *t.LatencyMS > 0 {
		suffix = fmt.Sprintf("  (%.1fs)", float64(*t.LatencyMS)/1000)
	}
	fmt.Fprintf(w, "%-*s  %s%s\n", width, who, lines[0], suffix)
	for _, l := range lines[1:] {
		fmt.Fprintf(w, "%-*s  %s\n", width, "", l)
	}
}

func countPersona(ts []converse.Turn) int {
	n := 0
	for _, t := range ts {
		if t.Role == "persona" {
			n++
		}
	}
	return n
}

// newCaller builds the persona's model. Keys are read from the environment only.
func newCaller(family llm.Family, model string, getenv func(string) (string, bool)) (llm.Model, error) {
	if family == "" {
		for _, kv := range keyVars {
			if v, ok := getenv(kv.env); ok && v != "" {
				family = kv.family
				break
			}
		}
		if family == "" {
			return nil, errors.New("no caller key: set ANTHROPIC_API_KEY, OPENAI_API_KEY or GEMINI_API_KEY")
		}
	}
	for _, kv := range keyVars {
		if kv.family != family {
			continue
		}
		key, _ := getenv(kv.env)
		if key == "" {
			return nil, fmt.Errorf("--caller %s needs %s in the environment", family, kv.env)
		}
		if model == "" && family != llm.Anthropic {
			return nil, fmt.Errorf("--caller %s needs --model", family)
		}
		return llm.New(llm.Config{Family: family, Model: model, APIKey: key})
	}
	return nil, fmt.Errorf("unknown --caller %q (anthropic, openai, gemini)", family)
}

// loadBot reads a bot config. ${NAME} resolves from the environment first,
// then from env_file (a path relative to the config), like the skill's
// converse.py. env_file values are used only for the bot config.
func loadBot(path string, getenv func(string) (string, bool)) (*bot.Bot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var head struct {
		EnvFile string `json:"env_file"`
	}
	_ = json.Unmarshal(raw, &head)
	fileVars := map[string]string{}
	if head.EnvFile != "" {
		envPath := head.EnvFile
		if !filepath.IsAbs(envPath) {
			envPath = filepath.Join(filepath.Dir(path), envPath)
		}
		if fileVars, err = readEnvFile(envPath); err != nil {
			return nil, fmt.Errorf("env_file: %w", err)
		}
	}
	lookup := func(name string) (string, bool) {
		if v, ok := getenv(name); ok {
			return v, true
		}
		v, ok := fileVars[name]
		return v, ok
	}
	b, err := bot.New(raw, bot.Options{Env: lookup})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

func readEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	vars := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(k), "export "))
		vars[k] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return vars, sc.Err()
}

func writeRun(path string, p converse.Persona, caller llm.Model, res *converse.Result) error {
	var out runJSON
	out.Persona.Name = p.Name
	out.Persona.Title = p.Title
	out.Status = "done"
	if !res.OK() {
		out.Status = "failed"
		out.Error = &res.Error
	}
	out.Transcript = res.Transcript
	if out.Transcript == nil {
		out.Transcript = []converse.Turn{}
	}
	out.Ended = res.Ended
	out.Caller = map[string]string{"family": string(caller.Family()), "model": caller.Name()}
	out.InputTokens, out.OutputTokens = res.Usage.InputTokens, res.Usage.OutputTokens
	out.StartedAt, out.FinishedAt = res.StartedAt, res.FinishedAt
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func fail(w io.Writer, err error) int {
	fmt.Fprintf(w, "humbug converse: %s\n", err)
	return 1
}

func cmpOr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
