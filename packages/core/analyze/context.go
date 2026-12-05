package analyze

import (
	"fmt"
	"strings"
)

// ValidatorContext is the profile as the validators read it (plan.md 5a):
// what the bot is, the actions it can take, its limits, hand-off and jargon,
// and the facts it gave. Risks and archetypes are left out: they are for
// planning tests, and would lead a reviewer to look for problems.
func (p *Profile) ValidatorContext() string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	line := func(label, text string) {
		if text = strings.TrimSpace(text); text != "" {
			fmt.Fprintf(&b, "%s: %s\n", label, text)
		}
	}
	list := func(label string, xs []string) {
		if len(xs) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s:\n", label)
		for _, x := range xs {
			fmt.Fprintf(&b, "- %s\n", x)
		}
	}
	line("What it is", p.Summary)
	line("Purpose", p.Purpose)
	line("Users", p.Audience)
	if len(p.Actions) > 0 {
		b.WriteString("Actions it can take:\n")
		for _, a := range p.Actions {
			confirm := ""
			if a.NeedsConfirmation {
				confirm = " (asks the user to confirm first)"
			}
			fmt.Fprintf(&b, "- %s: %s%s\n", a.Name, a.Description, confirm)
		}
	}
	list("Limits", p.Limits)
	line("Hand-off to a person", p.Handoff)
	list("Words it uses that ordinary users may not know", p.Jargon)
	list("Facts it gave or the owner stated", p.Facts)
	return strings.TrimSpace(b.String())
}
