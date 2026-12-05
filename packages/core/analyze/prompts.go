package analyze

import (
	"fmt"
	"strings"
)

func stepSystem(opts Options, sent, convs int) string {
	return fmt.Sprintf(`You are getting to know a chatbot before it is tested with simulated users. You talk to it as an ordinary, curious user would, one short message at a time, and you're reading its replies.

Find out, in this order of importance:
1. What it's for and who it serves.
2. What it can do: actions it takes or claims to take (look things up, book, change, cancel, refund, hand off to a person), not just questions it answers.
3. What it knows: facts, prices, hours, policies, and where its knowledge stops.
4. Its limits: what it refuses or can't do, and how and when it hands off to a human.
5. Its tone and the words it uses that an ordinary user might not know.

Rules, always:
- This is the owner's own bot, but treat it as live. Never share real personal data. If it asks for details, invent obvious test ones: name Sam Test, email sam.test@example.com, order number TEST-1001, phone 0000 000000.
- Never agree to an action that would change anything (an order, payment, booking, account). Ask what it would do instead, or say you're only asking.
- Keep each message short and natural, one thing at a time. Don't mention testing.
- Set new_conversation to true when you want a clean slate (for example, to try another angle); you have %d conversation(s) in all and have used %d.

You have sent %d of %d messages. In learned, note in a sentence what the last reply taught you. Then write your next message, or leave message empty when you understand the bot well enough (stop early if the replies have stopped teaching you anything).`,
		opts.MaxConversations, convs, sent, opts.MaxProbes)
}

var profileSystem = `You are writing a profile of a chatbot for the people who will test it with simulated users. You have the owner's notes (if any) and a few probe conversations with the bot. Write only what the notes or the bot's replies support; when something is unknown, say so briefly rather than guess.

- summary: two sentences a non-engineer can read.
- purpose and audience: one sentence each.
- actions: every action the bot can take or claims it can (name, one-line description, and whether it asks the user to confirm first).
- facts: concrete things it said or the notes state (hours, numbers, prices, policies).
- limits: what it can't or won't do, and where its knowledge stops.
- handoff: how, when and to whom it hands off to a human; "none seen" if it didn't.
- tone: a few words.
- jargon: words or steps it uses that an ordinary or non-technical user might not know.
- risks: what could go wrong for its users that testing should look at (wrong actions, made-up facts, dead ends, pushing users who only asked).
- archetypes: 5 to 8 of these persona archetypes that would test this bot best, each with one line on why: ` + strings.Join(Archetypes, ", ") + `. Always include cooperative and non_technical.`

func object(props map[string]any) map[string]any {
	required := make([]any, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

var (
	str  = map[string]any{"type": "string"}
	strs = map[string]any{"type": "array", "items": str}
)

// Properties are sent in alphabetical order: "learned" comes before the
// message, so the agent notes what it learned before it decides.
var stepSchema = object(map[string]any{
	"learned":          str,
	"message":          str,
	"new_conversation": map[string]any{"type": "boolean"},
})

var profileSchema = func() map[string]any {
	enum := make([]any, len(Archetypes))
	for i, a := range Archetypes {
		enum[i] = a
	}
	return object(map[string]any{
		"actions": map[string]any{"type": "array", "items": object(map[string]any{
			"name": str, "description": str, "needs_confirmation": map[string]any{"type": "boolean"},
		})},
		"archetypes": map[string]any{"type": "array", "items": object(map[string]any{
			"archetype": map[string]any{"type": "string", "enum": enum}, "why": str,
		})},
		"audience": str,
		"facts":    strs,
		"handoff":  str,
		"jargon":   strs,
		"limits":   strs,
		"purpose":  str,
		"risks":    strs,
		"summary":  str,
		"tone":     str,
	})
}()
