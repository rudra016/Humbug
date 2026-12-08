package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// WebSocket bots (hb-119). A conversation holds one connection, opened in
// Open (after auth.login, with the config's headers on the handshake) and
// closed in End. Each persona turn sends say.body as one frame; the frames
// that come back are read with the response paths, like server-sent events
// (stream.go). A turn ends on a done frame (response.stream.done, else the
// common shapes in guessDone), or once the bot has said something and then
// gone quiet for response.stream.quiet_ms. Frames before the first persona
// turn are the greeting.

const defaultQuiet = 2 * time.Second

// errWSClosed marks a connection the bot closed or dropped.
var errWSClosed = errors.New("bot: the bot's WebSocket closed")

// wsFrame is one message from the bot.
type wsFrame struct {
	data any // decoded JSON, else the text
	raw  string
	at   time.Time
}

// wsConn is an open connection and the goroutine reading it.
type wsConn struct {
	conn   *websocket.Conn
	frames chan wsFrame
	done   chan struct{} // closed when the reader stops
	err    error         // why it stopped; read only after done
	cancel context.CancelFunc
	once   sync.Once
}

func (w *wsConn) readLoop(ctx context.Context) {
	defer close(w.done)
	for {
		_, data, err := w.conn.Read(ctx)
		if err != nil {
			w.err = err
			return
		}
		f := wsFrame{data: parse(data), raw: string(data), at: time.Now()}
		select {
		case w.frames <- f:
		case <-ctx.Done():
			w.err = ctx.Err()
			return
		}
	}
}

func (w *wsConn) isDone() bool {
	select {
	case <-w.done:
		return true
	default:
		return false
	}
}

// closedError explains why the reader stopped. Call it after done.
func (w *wsConn) closedError() error {
	if code := websocket.CloseStatus(w.err); code != -1 {
		return fmt.Errorf("%w (code %d)", errWSClosed, int(code))
	}
	return fmt.Errorf("%w: %v", errWSClosed, w.err)
}

func (w *wsConn) close() {
	w.once.Do(func() {
		_ = w.conn.Close(websocket.StatusNormalClosure, "")
		w.cancel()
	})
}

func (b *Bot) setupWS(cfg Config) error {
	if err := checkWSURL(cfg.URL); err != nil {
		return fmt.Errorf("bot: %w", err)
	}
	b.wsURL = cfg.URL
	b.start, b.end = cfg.Start, cfg.End
	b.say = cfg.Say
	if b.say == nil || b.say.Body == nil {
		b.say = &Step{Body: map[string]any{"message": "{{message}}", "session": "{{session}}"}}
	}
	return nil
}

func checkWSURL(raw string) error {
	if raw == "" {
		return errors.New("url is required")
	}
	u, err := url.Parse(placeholder.ReplaceAllString(raw, "x"))
	if err != nil || (u.Scheme != "ws" && u.Scheme != "wss") || u.Host == "" {
		return fmt.Errorf("url must be an absolute ws or wss URL, got %q", raw)
	}
	return nil
}

// wsQuiet is how long a bot may pause, once it has said something, before
// its turn counts as over: StreamSpec.QuietMS, else 2 s, within the timeout.
func (b *Bot) wsQuiet() time.Duration {
	d := defaultQuiet
	if b.resp.Stream != nil && b.resp.Stream.QuietMS > 0 {
		d = time.Duration(b.resp.Stream.QuietMS) * time.Millisecond
	}
	return min(d, b.timeout)
}

// connect opens the conversation's connection; a 401 on the handshake means
// one new login and one more try.
func (c *Conversation) connect(ctx context.Context) error {
	err := c.dial(ctx)
	if se, ok := errors.AsType[*StatusError](err); ok && se.Status == http.StatusUnauthorized && c.bot.auth != nil {
		if lerr := c.logIn(ctx); lerr != nil {
			return lerr
		}
		err = c.dial(ctx)
	}
	return err
}

func (c *Conversation) dial(ctx context.Context) error {
	vars := c.vars("")
	h := http.Header{}
	for k, v := range c.bot.headers {
		h.Set(k, fillString(v, vars, nil))
	}
	target := fillURL(c.bot.wsURL, vars)
	path := "/"
	if u, err := url.Parse(target); err == nil && u.Path != "" {
		path = u.Path
	}
	dctx, cancel := context.WithTimeout(ctx, c.bot.timeout)
	defer cancel()
	conn, resp, err := websocket.Dial(dctx, target, &websocket.DialOptions{HTTPClient: c.client, HTTPHeader: h})
	if err != nil {
		host := target
		if u, perr := url.Parse(target); perr == nil {
			host = u.Host
		}
		switch {
		case resp != nil && resp.StatusCode/100 == 2:
			return fmt.Errorf("bot: %s answered HTTP %d instead of opening a WebSocket; check the URL", path, resp.StatusCode)
		case resp != nil && resp.StatusCode != http.StatusSwitchingProtocols:
			return &StatusError{Status: resp.StatusCode, Method: http.MethodGet, Path: path}
		case errors.Is(err, ErrPrivateAddress):
			return fmt.Errorf("%w (%s)", ErrPrivateAddress, host)
		case errors.Is(dctx.Err(), context.DeadlineExceeded):
			return fmt.Errorf("bot: timed out after %s opening the WebSocket", c.bot.timeout)
		default:
			return fmt.Errorf("bot: can't open a WebSocket to %s: %w", host, err)
		}
	}
	conn.SetReadLimit(maxResponseBytes)
	rctx, rcancel := context.WithCancel(context.WithoutCancel(ctx))
	w := &wsConn{conn: conn, frames: make(chan wsFrame, 256), done: make(chan struct{}), cancel: rcancel}
	go w.readLoop(rctx)
	if c.ws != nil {
		c.ws.close()
	}
	c.ws = w
	return nil
}

// write sends a filled frame template: a string as text, anything else as JSON.
func (c *Conversation) write(ctx context.Context, step *Step, message string) error {
	if step == nil || step.Body == nil {
		return nil
	}
	var data []byte
	switch v := fill(step.Body, c.vars(message)).(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return fmt.Errorf("bot: encode frame: %w", err)
		}
	}
	wctx, cancel := context.WithTimeout(ctx, c.bot.timeout)
	defer cancel()
	if err := c.ws.conn.Write(wctx, websocket.MessageText, data); err != nil {
		if c.ws.isDone() {
			return c.ws.closedError()
		}
		return fmt.Errorf("%w: %v", errWSClosed, err)
	}
	return nil
}

// collect reads one turn's frames: until a done frame, or until the bot has
// said something and then gone quiet, or the timeout. A greeting may also be
// nothing at all: it ends after the quiet gap even without text.
func (c *Conversation) collect(ctx context.Context, sent time.Time, greeting bool) (*stream, string, error) {
	w, quiet := c.ws, c.bot.wsQuiet()
	s := &stream{}
	var raw strings.Builder
	timeout := time.NewTimer(c.bot.timeout)
	defer timeout.Stop()
	gap := time.NewTimer(quiet)
	defer gap.Stop()
	armed, said := greeting, false

	take := func(f wsFrame) (done bool) {
		s.events = append(s.events, streamEvent{data: f.data, at: f.at.Sub(sent)})
		if raw.Len() < maxRawBytes {
			raw.WriteString(f.raw)
			raw.WriteByte('\n')
		}
		if c.bot.frameDone(f) {
			return true
		}
		said = said || c.bot.frameText(f.data) != ""
		if said || greeting {
			armed = true
			gap.Reset(quiet)
		}
		return false
	}
	out := func() string {
		r := raw.String()
		if len(r) > maxRawBytes {
			r = r[:maxRawBytes]
		}
		return r
	}
	for {
		var gapC <-chan time.Time
		if armed {
			gapC = gap.C
		}
		select {
		case f := <-w.frames:
			if take(f) {
				return s, out(), nil
			}
		case <-gapC:
			return s, out(), nil
		case <-timeout.C:
			if said {
				return s, out(), nil
			}
			return s, out(), fmt.Errorf("bot: timed out after %s", c.bot.timeout)
		case <-ctx.Done():
			return s, out(), ctx.Err()
		case <-w.done:
			for {
				select {
				case f := <-w.frames:
					if take(f) {
						return s, out(), nil
					}
					continue
				default:
				}
				break
			}
			return s, out(), w.closedError()
		}
	}
}

// frameText is a frame's text by the reply paths; "" for frames that say
// nothing, such as typing indicators.
func (b *Bot) frameText(data any) string {
	if str, ok := data.(string); ok {
		return strings.TrimSpace(str)
	}
	for _, p := range b.textPaths() {
		if t := strings.TrimSpace(stringAt(data, p)); t != "" {
			return t
		}
	}
	return ""
}

// frameDone reports whether a frame ends the bot's turn.
func (b *Bot) frameDone(f wsFrame) bool {
	if b.resp.Stream != nil && b.resp.Stream.Done != "" {
		return matchDone(b.resp.Stream.Done, strings.TrimSpace(f.raw), "", f.data)
	}
	return guessDone(f.raw, f.data)
}

// doneTypes are type or event values that commonly mark the end of a turn.
var doneTypes = []string{"done", "end", "complete", "completed", "message_end", "turn_end", "response.completed", "response.done"}

// guessDone spots the common end-of-turn frames when the config names none.
func guessDone(raw string, data any) bool {
	if strings.TrimSpace(raw) == "[DONE]" {
		return true
	}
	m, ok := data.(map[string]any)
	if !ok {
		return false
	}
	for _, k := range []string{"type", "event"} {
		if s, ok := m[k].(string); ok && slices.Contains(doneTypes, strings.ToLower(s)) {
			return true
		}
	}
	for _, k := range []string{"done", "is_final", "final"} {
		if v, ok := m[k].(bool); ok && v {
			return true
		}
	}
	return false
}

// matchDone checks a done marker against an event or frame: its data
// equals done, its event name does, "path=value" holds, or done is a path
// to a truthy value.
func matchDone(done, text, name string, data any) bool {
	if text == done || (name != "" && name == done) {
		return true
	}
	if path, want, ok := strings.Cut(done, "="); ok {
		for _, v := range getPath(data, strings.TrimSpace(path)) {
			if toText(v) == strings.TrimSpace(want) {
				return true
			}
		}
		return false
	}
	return anyTruthy(getPath(data, done))
}

// sendWS sends one frame and reads the turn. A connection found closed, or
// one that drops before the bot says anything, is re-dialled once and the
// frame sent again.
func (c *Conversation) sendWS(ctx context.Context, step *Step, message string) (*Reply, error) {
	redialed := false
	redial := func(cause error) error {
		if redialed {
			return cause
		}
		redialed = true
		return c.connect(ctx)
	}
	if c.ws == nil || c.ws.isDone() {
		cause := errWSClosed
		if c.ws != nil {
			cause = c.ws.closedError()
		}
		if err := redial(cause); err != nil {
			return &Reply{}, err
		}
	}
	for {
		sent := time.Now()
		if err := c.write(ctx, step, message); err != nil {
			if !errors.Is(err, errWSClosed) {
				return &Reply{}, err
			}
			if rerr := redial(err); rerr != nil {
				return &Reply{}, rerr
			}
			continue
		}
		s, raw, err := c.collect(ctx, sent, false)
		if errors.Is(err, errWSClosed) && !c.bot.streamSaid(s) {
			if rerr := redial(err); rerr != nil {
				return c.wsReply(s, raw, sent), rerr
			}
			continue
		}
		if errors.Is(err, errWSClosed) {
			err = nil // it answered, then closed: the next turn re-dials
		}
		return c.wsReply(s, raw, sent), err
	}
}

// streamSaid reports whether any frame carried text.
func (b *Bot) streamSaid(s *stream) bool {
	for _, ev := range s.events {
		if b.frameText(ev.data) != "" {
			return true
		}
	}
	return false
}

// wsReply turns a turn's frames into a Reply and applies it to the
// conversation, as send does for HTTP replies.
func (c *Conversation) wsReply(s *stream, raw string, sent time.Time) *Reply {
	reply := &Reply{Status: http.StatusSwitchingProtocols, Raw: c.redact(raw), Events: len(s.events), Latency: time.Since(sent)}
	if n := len(s.events); n > 0 {
		reply.Latency = s.events[n-1].at // to the turn's last frame, not the quiet gap after it
	}
	var session string
	reply.Lines, session, reply.Ended, reply.Notes, reply.FirstLatency = c.bot.readFrames(s)
	reply.FirstLatency = min(reply.FirstLatency, reply.Latency)
	c.apply(reply, session)
	return reply
}

// drainWS reads frames that came after the last turn ended, for a session id
// or an end signal; their text isn't part of any turn.
func (c *Conversation) drainWS() {
	if c.ws == nil {
		return
	}
	s := &stream{}
	for {
		select {
		case f := <-c.ws.frames:
			s.events = append(s.events, streamEvent{data: f.data})
			continue
		default:
		}
		break
	}
	if len(s.events) == 0 {
		return
	}
	_, session, ended, _, _ := c.bot.readFrames(s)
	if session != "" {
		c.session = session
	}
	if ended != "" && c.over == "" {
		c.over = ended
	}
}

// openWS connects, sends the start frame if there is one, and reads the
// greeting. The reply is nil when the bot said nothing.
func (c *Conversation) openWS(ctx context.Context) (*Reply, error) {
	c.session = randomID()
	sent := time.Now() // a greeting is timed from opening the connection
	if err := c.connect(ctx); err != nil {
		return nil, err
	}
	if err := c.write(ctx, c.bot.start, ""); err != nil {
		return &Reply{}, err
	}
	s, raw, err := c.collect(ctx, sent, true)
	if errors.Is(err, errWSClosed) && len(s.events) == 0 {
		err = nil // closed right after opening: the first turn re-dials
	}
	if len(s.events) == 0 && err == nil {
		return nil, nil
	}
	return c.wsReply(s, raw, sent), err
}

// closeWS sends the end frame, if any, and closes the connection.
func (c *Conversation) closeWS(ctx context.Context) error {
	if c.ws == nil {
		return nil
	}
	defer c.ws.close()
	if c.bot.end == nil || c.ws.isDone() {
		return nil
	}
	return c.write(ctx, c.bot.end, "")
}
