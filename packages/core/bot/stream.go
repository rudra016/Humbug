package bot

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

// Streamed replies (hb-118). A response sent as server-sent events is read
// event by event and the text of each event joined into one reply. Nothing
// needs configuring for the common shapes; response.stream overrides.

const defaultStreamIdle = 30 * time.Second

// StreamSpec overrides how a streamed reply is read.
type StreamSpec struct {
	// Text is the path to an event's text, e.g. "choices[0].delta.content".
	// Empty means response.reply, then the common shapes (streamTextPaths).
	Text string `json:"text,omitempty"`
	// Event keeps only events with this "event:" name for the text; session,
	// ends and notes are read from every event.
	Event string `json:"event,omitempty"`
	// Done ends the reply early: an event whose data equals it, whose name
	// equals it, or where it is a path to a truthy value. "[DONE]" and the
	// end of the body always end it.
	Done string `json:"done,omitempty"`
	// IdleMS is how long the stream may go without a line before it counts
	// as stalled (default 30000), within the bot's overall timeout.
	IdleMS int `json:"idle_ms,omitempty"`
	// QuietMS (WebSocket bots) is how long the bot may pause, once it has
	// said something, before its turn counts as over (default 2000).
	QuietMS int `json:"quiet_ms,omitempty"`
}

// streamTextPaths are tried in order when no path is set. The first that
// yields a string is kept for the rest of the stream, so a closing event
// that repeats the whole answer (as OpenAI's Responses API does) isn't added
// twice.
var streamTextPaths = []string{
	"choices[0].delta.content", // OpenAI chat completions
	"delta.text",               // Anthropic content_block_delta
	"delta",                    // OpenAI Responses, Vercel AI SDK, custom {delta}
	"text", "content", "token", "message",
}

// stream is a reply read as server-sent events.
type stream struct {
	events []streamEvent
}

type streamEvent struct {
	name string
	data any           // decoded JSON, else the data text
	at   time.Duration // since the request was sent
}

var errStreamIdle = errors.New("stream idle")

// isStream reports whether a response is server-sent events: by its
// Content-Type, or, when that says nothing useful, by how the body starts.
func isStream(contentType string, br *bufio.Reader) bool {
	ct := strings.ToLower(contentType)
	if strings.HasPrefix(ct, "text/event-stream") {
		return true
	}
	if ct != "" && !strings.HasPrefix(ct, "text/plain") && !strings.HasPrefix(ct, "application/octet-stream") {
		return false
	}
	head, _ := br.Peek(6)
	return bytes.HasPrefix(head, []byte("data:")) || bytes.HasPrefix(head, []byte("event:"))
}

// readSSE reads events until [DONE], spec.Done or the end of the body. touch
// is called on every line so the caller's idle timer can be reset. raw
// collects the start of the stream for debugging.
func readSSE(r io.Reader, spec *StreamSpec, sent time.Time, touch func(), raw *bytes.Buffer) (*stream, error) {
	s := &stream{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), maxResponseBytes)
	var name string
	var data []string
	dispatch := func() (done bool) {
		defer func() { name, data = "", nil }()
		if len(data) == 0 {
			return false
		}
		text := strings.Join(data, "\n")
		if strings.TrimSpace(text) == "[DONE]" {
			return true
		}
		ev := streamEvent{name: name, data: text, at: time.Since(sent)}
		var v any
		if json.Unmarshal([]byte(text), &v) == nil {
			ev.data = v
		}
		s.events = append(s.events, ev)
		return spec != nil && spec.Done != "" && matchDone(spec.Done, text, name, ev.data)
	}
	for sc.Scan() {
		touch()
		line := sc.Text()
		if raw.Len() < maxRawBytes {
			raw.WriteString(line)
			raw.WriteByte('\n')
		}
		switch {
		case line == "":
			if dispatch() {
				return s, nil
			}
		case strings.HasPrefix(line, ":"): // comment / keep-alive
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		case strings.HasPrefix(line, "event:"):
			name = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		}
	}
	if err := sc.Err(); err != nil {
		return s, err
	}
	dispatch()
	return s, nil
}

// readStream turns a stream into a reply: the joined text, and session, ends
// and notes from any event. first is when the first text arrived.
func (b *Bot) readStream(s *stream) (lines []string, session, ended string, notes []string, first time.Duration) {
	return b.readEvents(s, false)
}

// readFrames is readStream for WebSocket frames: each frame's text is a line
// of its own, unless the frames carry deltas (a token at a time), which are
// joined as a stream's are.
func (b *Bot) readFrames(s *stream) (lines []string, session, ended string, notes []string, first time.Duration) {
	return b.readEvents(s, true)
}

// deltaPaths hold a piece of a reply rather than a whole line.
var deltaPaths = []string{"choices[0].delta.content", "delta.text", "delta", "token"}

// textPaths are where an event's text is looked for, in order.
func (b *Bot) textPaths() []string {
	switch {
	case b.resp.Stream != nil && b.resp.Stream.Text != "":
		return []string{b.resp.Stream.Text}
	case b.resp.Reply != "":
		return append([]string{b.resp.Reply}, streamTextPaths...)
	}
	return streamTextPaths
}

func (b *Bot) readEvents(s *stream, frames bool) (lines []string, session, ended string, notes []string, first time.Duration) {
	var spec StreamSpec
	if b.resp.Stream != nil {
		spec = *b.resp.Stream
	}
	paths := b.textPaths()
	locked := ""
	var parts []string
	for _, ev := range s.events {
		if spec.Event == "" || ev.name == spec.Event || (ev.name == "" && spec.Event == "message") {
			t := ""
			if str, ok := ev.data.(string); ok {
				t = str
			} else if locked != "" {
				t = stringAt(ev.data, locked)
			} else {
				for _, p := range paths {
					if t = stringAt(ev.data, p); t != "" {
						locked = p
						break
					}
				}
			}
			if first == 0 && strings.TrimSpace(t) != "" {
				first = max(ev.at, 1) // nonzero: zero means no text came
			}
			if t != "" {
				parts = append(parts, t)
			}
		}
		if session == "" {
			if b.resp.Session == "" {
				session = guessSession(ev.data)
			} else if found := getPath(ev.data, b.resp.Session); len(found) > 0 {
				session = toText(found[0])
			}
		}
		if ended == "" && len(b.resp.Ends) == 0 {
			ended = guessEnded(ev.data)
		}
		for _, path := range slices.Sorted(maps.Keys(b.resp.Ends)) {
			if ended == "" && anyTruthy(getPath(ev.data, path)) {
				ended = b.resp.Ends[path]
			}
		}
		for _, path := range slices.Sorted(maps.Keys(b.resp.Notes)) {
			if found := getPath(ev.data, path); anyTruthy(found) {
				note := strings.ReplaceAll(b.resp.Notes[path], "{value}", toText(found[0]))
				if !slices.Contains(notes, note) {
					notes = append(notes, note)
				}
			}
		}
	}
	if frames && !slices.Contains(deltaPaths, locked) {
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				lines = append(lines, p)
			}
		}
		return lines, session, ended, notes, first
	}
	if t := strings.TrimSpace(strings.Join(parts, "")); t != "" {
		lines = []string{t}
	}
	return lines, session, ended, notes, first
}

// stringAt is the string values at path, joined; "" when there are none.
func stringAt(data any, path string) string {
	var out strings.Builder
	for _, v := range getPath(data, path) {
		if s, ok := v.(string); ok {
			out.WriteString(s)
		}
	}
	return out.String()
}

// streamIdle is the idle limit for a stream: StreamSpec.IdleMS, else 30 s,
// never more than the bot's timeout.
func (b *Bot) streamIdle() time.Duration {
	d := defaultStreamIdle
	if b.resp.Stream != nil && b.resp.Stream.IdleMS > 0 {
		d = time.Duration(b.resp.Stream.IdleMS) * time.Millisecond
	}
	return min(d, b.timeout)
}

// idleError explains a stream that stopped mid-reply.
func (b *Bot) idleError(ctx context.Context) error {
	if errors.Is(context.Cause(ctx), errStreamIdle) {
		return fmt.Errorf("bot: the bot's stream went quiet for %s", b.streamIdle())
	}
	return nil
}
