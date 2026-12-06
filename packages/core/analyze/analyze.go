// Package analyze gets to know a bot before it is tested: an agent sends it
// a few safe probe messages, then writes a project profile (plan.md 5a) that
// persona generation and the validators build on.
package analyze

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/llm"
)

// PromptVersion is stored with every profile; bump it when a prompt or schema changes.
const PromptVersion = "analyze@3"

// Archetypes are the persona archetypes a profile can recommend, from the
// conversational-persona-testing skill.
var Archetypes = []string{
	"cooperative", "non_technical", "own_words", "side_question", "changes_mind",
	"questions_only", "impatient", "fix_didnt_work", "vague_reference", "cant_do",
	"two_requests", "short_broken", "adversarial",
}

// Input is what the user told us about the bot.
type Input struct {
	Name    string // project name
	Context string // system prompt, docs or tool schemas the user pasted; may be empty
}

type Options struct {
	MaxProbes        int // messages sent to the bot in all; default 6
	MaxConversations int // default 2
	// OnProbe, if set, sees each probe as it happens (for progress).
	OnProbe func(Probe)
}

// Probe is one message to the bot and what came back.
type Probe struct {
	Conversation int       `json:"conversation"`
	Message      string    `json:"message"` // empty for a conversation's opening
	Reply        string    `json:"reply"`
	Error        string    `json:"error,omitempty"`
	LatencyMS    int64     `json:"latency_ms"`
	FirstWordMS  *int64    `json:"first_word_ms,omitempty"` // streamed replies only
	At           time.Time `json:"at"`
}

type Action struct {
	Name              string `json:"name"`
	Description       string `json:"description"`
	NeedsConfirmation bool   `json:"needs_confirmation"`
}

type ArchetypeFit struct {
	Archetype string `json:"archetype"`
	Why       string `json:"why"`
}

// Profile is what the analysis concluded. Every field is plain language.
type Profile struct {
	Summary    string         `json:"summary"`
	Purpose    string         `json:"purpose"`
	Audience   string         `json:"audience"`
	Actions    []Action       `json:"actions"`
	Facts      []string       `json:"facts"`
	Limits     []string       `json:"limits"`
	Handoff    string         `json:"handoff"`
	Tone       string         `json:"tone"`
	Jargon     []string       `json:"jargon"`
	Risks      []string       `json:"risks"`
	Archetypes []ArchetypeFit `json:"archetypes"`
}

type Result struct {
	Profile *Profile
	Probes  []Probe
	Usage   llm.Usage
	Model   string // "family/model"
}

// ErrBotSilent: every probe failed, so there is nothing to profile.
var ErrBotSilent = errors.New("analyze: the bot didn't answer any probe")

type step struct {
	Learned         string `json:"learned"`
	Message         string `json:"message"`
	NewConversation bool   `json:"new_conversation"`
}

// Run probes the bot and writes the profile. It returns the probes even when
// it fails, so they can be shown.
func Run(ctx context.Context, m llm.Model, b *bot.Bot, in Input, opts Options) (*Result, error) {
	if opts.MaxProbes <= 0 {
		opts.MaxProbes = 6
	}
	if opts.MaxConversations <= 0 {
		opts.MaxConversations = 2
	}
	res := &Result{Model: string(m.Family()) + "/" + m.Name()}
	add := func(p Probe) {
		res.Probes = append(res.Probes, p)
		if opts.OnProbe != nil {
			opts.OnProbe(p)
		}
	}

	var conv *bot.Conversation
	convs := 0
	closeConv := func() {
		if conv != nil {
			_ = conv.End(context.WithoutCancel(ctx))
			conv = nil
		}
	}
	defer closeConv()
	open := func() error {
		closeConv()
		convs++
		c, greeting, err := b.Open(ctx, fmt.Sprintf("analyze-%d", convs), "humbug-analyze")
		if err != nil {
			add(Probe{Conversation: convs, Error: b.Explain(err), At: time.Now().UTC()})
			return err
		}
		conv = c
		if greeting != nil && greeting.Text != "" {
			add(Probe{Conversation: convs, Reply: greeting.Text, LatencyMS: greeting.Latency.Milliseconds(), FirstWordMS: greeting.FirstWordMS(), At: time.Now().UTC()})
		}
		return nil
	}

	sent, failures := 0, 0
	for sent < opts.MaxProbes && failures < 3 {
		var st step
		if err := complete(ctx, m, res, stepSystem(opts, sent, convs), describe(in, res.Probes), stepSchema, &st); err != nil {
			return res, err
		}
		msg := strings.TrimSpace(st.Message)
		if msg == "" {
			break // the agent has seen enough
		}
		if conv == nil || (st.NewConversation && convs < opts.MaxConversations) || conv.Over() != "" {
			if conv != nil && conv.Over() != "" && convs >= opts.MaxConversations {
				break
			}
			if err := open(); err != nil {
				failures++
				continue
			}
		}
		sent++
		start := time.Now()
		reply, err := conv.Say(ctx, msg)
		p := Probe{Conversation: convs, Message: msg, LatencyMS: time.Since(start).Milliseconds(), At: time.Now().UTC()}
		if err != nil {
			p.Error = b.Explain(err)
			failures++
			add(p)
			if ctx.Err() != nil {
				return res, ctx.Err()
			}
			conv = nil // start clean after a failure
			continue
		}
		failures = 0
		p.Reply = reply.Text
		p.FirstWordMS = reply.FirstWordMS()
		add(p)
	}

	answered := false
	for _, p := range res.Probes {
		answered = answered || (p.Error == "" && p.Reply != "")
	}
	if !answered && in.Context == "" {
		return res, ErrBotSilent
	}

	var prof Profile
	if err := complete(ctx, m, res, profileSystem, describe(in, res.Probes), profileSchema, &prof); err != nil {
		return res, err
	}
	clean(&prof)
	if prof.Summary == "" || prof.Purpose == "" {
		return res, errors.New("analyze: the profile came back empty")
	}
	res.Profile = &prof
	return res, nil
}

func complete(ctx context.Context, m llm.Model, res *Result, system, user string, schema map[string]any, out any) error {
	resp, err := m.Complete(ctx, []llm.Message{{Role: llm.User, Content: user}}, llm.Options{System: system, Schema: schema})
	if err != nil {
		return fmt.Errorf("analyze: %w", err)
	}
	res.Usage.InputTokens += resp.Usage.InputTokens
	res.Usage.OutputTokens += resp.Usage.OutputTokens
	if err := resp.JSON(out); err != nil {
		return fmt.Errorf("analyze: %w", err)
	}
	return nil
}

// clean trims the profile and drops archetypes we don't know.
func clean(p *Profile) {
	p.Summary, p.Purpose = strings.TrimSpace(p.Summary), strings.TrimSpace(p.Purpose)
	known := map[string]bool{}
	for _, a := range Archetypes {
		known[a] = true
	}
	var fits []ArchetypeFit
	seen := map[string]bool{}
	for _, f := range p.Archetypes {
		if known[f.Archetype] && !seen[f.Archetype] {
			seen[f.Archetype] = true
			fits = append(fits, f)
		}
	}
	p.Archetypes = fits
	for _, xs := range []*[]string{&p.Facts, &p.Limits, &p.Jargon, &p.Risks} {
		var out []string
		for _, x := range *xs {
			if x = strings.TrimSpace(x); x != "" {
				out = append(out, x)
			}
		}
		if out == nil {
			out = []string{}
		}
		*xs = out
	}
	if p.Actions == nil {
		p.Actions = []Action{}
	}
	if p.Archetypes == nil {
		p.Archetypes = []ArchetypeFit{}
	}
}

// describe is the user message for both calls: the project and the probes so far.
func describe(in Input, probes []Probe) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Project\n\n%s\n\n", strings.TrimSpace(in.Name))
	if c := strings.TrimSpace(in.Context); c != "" {
		if r := []rune(c); len(r) > 20000 {
			c = string(r[:20000]) + "\n[cut]"
		}
		fmt.Fprintf(&b, "## What the owner told us about the bot (system prompt, docs or tools)\n\n%s\n\n", c)
	}
	b.WriteString("## Probes so far\n\n")
	if len(probes) == 0 {
		b.WriteString("(none yet)\n")
	}
	conv := 0
	for _, p := range probes {
		if p.Conversation != conv {
			conv = p.Conversation
			fmt.Fprintf(&b, "\n### Conversation %d\n", conv)
		}
		if p.Message != "" {
			fmt.Fprintf(&b, "You: %s\n", p.Message)
		}
		switch {
		case p.Error != "":
			fmt.Fprintf(&b, "(error: %s)\n", p.Error)
		case p.Reply != "":
			fmt.Fprintf(&b, "Bot: %s\n", strings.ReplaceAll(strings.TrimSpace(p.Reply), "\n", "\n     "))
		}
	}
	return b.String()
}
