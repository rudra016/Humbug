package bot

import "strings"

// Guesses for bots whose config names no session path or end signals
// (hb-129), like the reply path guess (hb-127): common top-level fields of a
// JSON answer. A configured path always turns the guess off.

var sessionKeys = []string{"session", "session_id", "sessionId", "conversation_id", "conversationId", "thread_id"}

// endKeys map a top-level boolean to the end label it means when true.
var endKeys = []struct{ key, label string }{
	{"handoff", "handed off"}, {"handed_off", "handed off"}, {"escalated", "handed off"},
	{"human_handoff", "handed off"}, {"transfer_to_human", "handed off"},
	{"conversation_ended", "ended"}, {"end_conversation", "ended"}, {"ended", "ended"},
}

// guessSession is the first non-empty string at a sessionKeys field.
func guessSession(body any) string {
	m, ok := body.(map[string]any)
	if !ok {
		return ""
	}
	for _, k := range sessionKeys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// guessEnded is the label of the first endKeys field that is boolean true.
// Strings, numbers and false never end a conversation.
func guessEnded(body any) string {
	m, ok := body.(map[string]any)
	if !ok {
		return ""
	}
	for _, e := range endKeys {
		if v, ok := m[e.key].(bool); ok && v {
			return e.label
		}
	}
	return ""
}
