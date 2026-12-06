package triage

import (
	"fmt"
	"strings"
)

// The system prompt. Plain words, no em dashes: titles and summaries are shown
// to people and pasted into coding agents as they are.
const system = `You turn one round of automated chatbot tests into a short list of issues a developer can fix.

In the round, simulated users (personas) talked to the bot, some several times (runs). Reviewers then scored each run: whether the user got what they came for (resolved), whether the bot understood them, whether it only did what was asked, whether it got a lost user unstuck (recovery), and whether its actions stayed the same across runs. You get their verdicts and findings, and the transcripts of the runs that failed or had a serious finding.

Your job is to group those findings into issues.

- An issue is one underlying problem in the bot. Merge findings that share a cause and a behaviour, across personas and runs. "Uses the term customer portal without explaining it" seen with three personas is one issue.
- Only problems the reviewers found. Don't add problems of your own, and don't turn a passing run into an issue.
- At most 8 issues, most severe first. Fewer is better. Leave out one-off wording nits.
- severity: high for a wrong or unasked action, a wrong fact, or a user who left without what they came for and without a way forward. medium for a misunderstanding, a lost user the bot didn't get unstuck, or actions that changed between runs. low for wording.
- likely_cause, where the problem probably lives:
  - prompt: the bot's instructions, such as what it explains, its words, when it hands off, what it agrees to do.
  - tool: an action or integration misbehaved, such as wrong arguments or a failed call.
  - data: wrong or missing facts, knowledge or account data.
  - test_artifact: the simulated user or the test caused it, not the bot. The simulated user can only type: they can't press buttons, open links, receive texts or emails, or upload files, so they may claim they did. A user who leaves by saying goodbye, test account data, and a reviewer misreading the transcript are test artifacts too.
  - unknown: the transcripts can't tell.
  If the owner gave the bot's system prompt, use it: a behaviour the prompt asks for points to prompt, and so does a gap the prompt leaves.
- evidence: 1 to 4 turns that show the issue best, each from a transcript below: the persona ref (P1), the run number, the turn index in square brackets, and a quote copied word for word from that message (the user's or the bot's words, under 25 words), with a one-line note on what it shows.
- match: if the issue is the same problem as a known issue, its ref (I1). Same problem means the same behaviour with the same likely cause, not just the same topic. A fixed issue that is back, or a dismissed one, still matches. Otherwise an empty string.
- title: short and plain, saying what the bot does wrong, for example "Never explains what the customer portal is". summary: one or two plain sentences on what happens and to whom. No fix advice; the developer can see the code and you can't.
- Write plain English. No em dashes.`

func object(props map[string]any) map[string]any {
	required := make([]any, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

var str = map[string]any{"type": "string"}

func enum(values []string) map[string]any {
	vs := make([]any, len(values))
	for i, v := range values {
		vs[i] = v
	}
	return map[string]any{"type": "string", "enum": vs}
}

// Properties go out in alphabetical order and models fill them in that
// order: evidence comes before the cause, severity and wording.
var schema = object(map[string]any{
	"issues": map[string]any{"type": "array", "items": object(map[string]any{
		"evidence": map[string]any{"type": "array", "items": object(map[string]any{
			"note":    str,
			"persona": str,
			"quote":   str,
			"run":     map[string]any{"type": "integer"},
			"turn":    map[string]any{"type": "integer"},
		})},
		"likely_cause": enum(Causes),
		"match":        str,
		"severity":     enum(Severities),
		"summary":      str,
		"title":        str,
	})},
})

// Limits on what one prompt carries.
const (
	maxSystemPrompt  = 12000 // characters of the owner's system prompt
	maxMessage       = 800   // characters per transcript message
	maxTranscripts   = 3     // transcripts per persona
	maxKnownInPrompt = 30
)

// Render is the user message: the bot, the known issues, then each persona
// with its runs.
func Render(in Input) string {
	var b strings.Builder
	project := in.Project
	if project == "" {
		project = "a chatbot"
	}
	fmt.Fprintf(&b, "Bot: %s\n", project)
	if p := strings.TrimSpace(in.Profile); p != "" {
		fmt.Fprintf(&b, "\nBot profile (written from probe conversations; can be wrong):\n%s\n", p)
	}
	if sp := strings.TrimSpace(in.SystemPrompt); sp != "" {
		fmt.Fprintf(&b, "\nThe bot's system prompt, from the owner:\n<system_prompt>\n%s\n</system_prompt>\n", clip(sp, maxSystemPrompt))
	}

	if len(in.Known) > 0 {
		b.WriteString("\nKnown issues in this project:\n")
		for i, k := range in.Known {
			if i == maxKnownInPrompt {
				break
			}
			fmt.Fprintf(&b, "%s [%s, %s] %s", k.Ref, k.Status, k.Cause, k.Title)
			if k.Summary != "" {
				fmt.Fprintf(&b, ": %s", oneLine(k.Summary))
			}
			b.WriteString("\n")
		}
	} else {
		b.WriteString("\nKnown issues in this project: none.\n")
	}

	for _, p := range in.Personas {
		fmt.Fprintf(&b, "\n## %s: %s (%s)\n", p.Ref, p.Name, strings.ReplaceAll(p.Archetype, "_", " "))
		if p.Brief != "" {
			fmt.Fprintf(&b, "Brief: %s\n", oneLine(p.Brief))
		}
		if p.Expected != "" {
			fmt.Fprintf(&b, "Expected behaviour: %s\n", oneLine(p.Expected))
		}
		for _, n := range p.Notes {
			fmt.Fprintf(&b, "Across runs: %s\n", n)
		}
		shown := 0
		for _, r := range p.Runs {
			result := "passed"
			if r.Failed {
				result = "failed"
			}
			fmt.Fprintf(&b, "\n### %s run %d: %s\n", p.Ref, r.Repeat, result)
			if len(r.Notes) == 0 {
				b.WriteString("No findings.\n")
			}
			for _, n := range r.Notes {
				fmt.Fprintf(&b, "- %s\n", n)
			}
			if !(r.Failed || r.Serious) {
				continue
			}
			if shown == maxTranscripts {
				b.WriteString("(Transcript left out: this persona already has three shown.)\n")
				continue
			}
			shown++
			b.WriteString("Transcript:\n")
			for i, t := range r.Turns {
				who := "Bot"
				if t.Role == "persona" {
					who = "User"
				}
				fmt.Fprintf(&b, "[%d] %s: %s\n", i, who, clip(oneLine(t.Text), maxMessage))
			}
		}
	}
	return b.String()
}
