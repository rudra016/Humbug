package converse

import (
	"regexp"
	"strings"
)

// Persona is one brief, in the reference skill's PERSONAS.md format:
//
//	## p2: Walter, 78, doesn't follow technical words
//	Run prefix: p2. Caller id: test-acct-2. <what he knows>
//	You are Walter, 78, ...
//	Your first message, exactly: "..."
//
//	---
//	Expected (validators only): ...
//
// Everything above the first "---" line is the caller's part. Everything below
// it is for validators only and is never sent to the caller model: a caller
// that knows the expected behaviour steers the bot towards it.
type Persona struct {
	// Title is the heading without its "pN:" prefix.
	Title string
	// Name is the title up to the first comma ("Walter").
	Name string
	// Prefix is the run prefix from the heading ("p2"), if any.
	Prefix string
	// CallerID comes from a "Caller id: ..." line, if any.
	CallerID string
	// Brief is the caller's part, sent to the caller model.
	Brief string
	// Hidden is the validators' part. Never send it to the caller.
	Hidden string
	// UnknownTerms are words this persona doesn't know. The caller is told
	// them, and asks about one only when it needs that step (plan.md
	// section 7).
	UnknownTerms []string
}

var (
	headingRe  = regexp.MustCompile(`^#{1,6}\s+(.*)$`)
	prefixRe   = regexp.MustCompile(`^(p\d+)\s*:\s*`)
	callerIDRe = regexp.MustCompile(`(?i)caller id:\s*([^\s.,;]+)`)
)

// ParsePersona reads a brief. fallbackName is used when there is no heading
// (for example the file name).
func ParsePersona(text, fallbackName string) Persona {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	brief, hidden := text, ""
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			brief = strings.Join(lines[:i], "\n")
			hidden = strings.Join(lines[i+1:], "\n")
			break
		}
	}
	p := Persona{Brief: strings.TrimSpace(brief), Hidden: strings.TrimSpace(hidden)}

	for _, line := range strings.Split(p.Brief, "\n") {
		if m := headingRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			p.Title = strings.TrimSpace(m[1])
			if pm := prefixRe.FindStringSubmatch(p.Title); pm != nil {
				p.Prefix = pm[1]
				p.Title = strings.TrimSpace(p.Title[len(pm[0]):])
			}
			break
		}
	}
	if p.Title == "" {
		p.Title = fallbackName
	}
	p.Name, _, _ = strings.Cut(p.Title, ",")
	p.Name = strings.TrimSpace(p.Name)
	if m := callerIDRe.FindStringSubmatch(p.Brief); m != nil && !strings.HasPrefix(m[1], "<") {
		p.CallerID = m[1]
	}
	return p
}
