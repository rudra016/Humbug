// Package bot talks to the bot under test, one persona turn at a time. It
// ports the reference skill's bot.json (conversational-persona-testing,
// references/adapter-config.md) to Go so the hosted workers and the local
// runner share one implementation.
//
// Two adapter types live here:
//
//   - "http": start/say/end request templates with {{placeholders}}, and
//     response paths that pull out the reply, a session id and end signals.
//   - "chat_completions": an OpenAI-compatible chat endpoint; a preset of
//     the http adapter that sends the whole conversation each turn.
//   - "websocket": one connection per conversation; each turn is a frame
//     sent and the frames that come back (websocket.go).
//
// Either type can sit behind a login (auth.login, hb-107): each conversation
// logs in first, keeps its own cookies like a browser, sends the token it got
// back as {{token}}, and logs in again when the token runs out or the bot
// answers 401. Secret values and tokens are redacted from every reply.
//
// The "command" adapter (a local process per turn) is runner-only and not
// implemented yet.
package bot

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	defaultTimeout   = 60 * time.Second
	maxTimeout       = 5 * time.Minute
	defaultMaxTurns  = 20
	maxResponseBytes = 1 << 20
	maxRawBytes      = 4 << 10
	// renewBefore is how long before a token's expires_in runs out it is renewed.
	renewBefore = 15 * time.Second
	// minRedact is the shortest secret value redacted from replies; shorter
	// ones would blank out ordinary words.
	minRedact = 4
	redacted  = "[redacted]"
)

// Step is one request: start (open a conversation), say (one persona turn)
// or end (close it). URL defaults to the config's top-level url, Method to POST.
// Body is a JSON template; leave it out to send no body.
type Step struct {
	URL     string            `json:"url,omitempty"`
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    any               `json:"body,omitempty"`
}

// ResponseSpec says where things are in the bot's response. Paths are dotted
// keys, [0] for one list item, [-1] for the last, [] for every item.
type ResponseSpec struct {
	// Reply is the path to the bot's lines. Empty means the whole body, which
	// suits plain-text responses.
	Reply string `json:"reply,omitempty"`
	// Session is read from any response that has it and sent back as {{session}}.
	Session string `json:"session,omitempty"`
	// Ends maps a path to a label: when the value is truthy the bot has ended
	// the conversation (handed off, hung up, closed the chat).
	Ends map[string]string `json:"ends,omitempty"`
	// Notes maps a path to a label reported without ending. "{value}" in the
	// label is replaced with the value.
	Notes map[string]string `json:"notes,omitempty"`
	// Stream overrides how a reply sent as server-sent events is read.
	// Streams are detected without it.
	Stream *StreamSpec `json:"stream,omitempty"`
}

// Auth logs in before each conversation.
type Auth struct {
	// Login is the login request, e.g. POST /auth/login with
	// {"client_id": "${SHOP_ID}", "client_secret": "${SHOP_SECRET}"}. Its
	// URL defaults to the config's url.
	Login *Step `json:"login,omitempty"`
	// Token is the path to the token in the login reply, such as
	// "access_token"; it is sent as {{token}}, typically in headers:
	// {"Authorization": "Bearer {{token}}"}. Leave it out for a cookie
	// session: cookies the login sets are kept for the conversation either way.
	Token string `json:"token,omitempty"`
	// ExpiresIn is the path to the token's lifetime in seconds, such as
	// "expires_in". When set, the conversation logs in again just before it
	// runs out; a 401 always triggers one new login and a retry.
	ExpiresIn string `json:"expires_in,omitempty"`
}

// Config is a project's bot_config. It is the reference skill's bot.json plus
// a "type" and a top-level "url" (what the projects API stores).
//
// Placeholders, filled per request: {{message}}, {{history}} (the whole
// conversation as [{"role": "user"|"assistant", "content": ...}]),
// {{session}}, {{caller}}, {{run}}, {{turn}}, {{token}} (from auth.login).
// ${NAME} reads a secret through Options.Env.
type Config struct {
	Type string `json:"type,omitempty"`
	// Adapter is the skill's name for Type, accepted so its bot.json files load.
	Adapter  string            `json:"adapter,omitempty"`
	URL      string            `json:"url,omitempty"`
	TimeoutS float64           `json:"timeout_s,omitempty"`
	MaxTurns int               `json:"max_turns,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Start    *Step             `json:"start,omitempty"`
	Say      *Step             `json:"say,omitempty"`
	End      *Step             `json:"end,omitempty"`
	Response ResponseSpec      `json:"response,omitzero"`
	Auth     *Auth             `json:"auth,omitempty"`

	// chat_completions only.
	Model  string         `json:"model,omitempty"`
	System string         `json:"system,omitempty"`
	Params map[string]any `json:"params,omitempty"` // extra body fields, e.g. temperature
}

// Options control how a Bot reaches the network.
type Options struct {
	// Env resolves ${NAME} in the config. The runner passes os.LookupEnv; the
	// hosted API passes the project's stored secrets, never the server's own
	// environment. Nil means any ${NAME} is an error.
	Env func(name string) (string, bool)
	// DenyPrivateNetworks refuses loopback, private and link-local addresses.
	// Set it for anything that runs on our servers.
	DenyPrivateNetworks bool
}

var (
	ErrCommandAdapter = errors.New(`bot: the "command" adapter runs only in the local runner, and isn't available yet`)
	ErrOver           = errors.New("bot: the bot ended the conversation")
	ErrTurnCap        = errors.New("bot: turn cap reached")
	ErrClosed         = errors.New("bot: conversation already ended")
	ErrLogin          = errors.New("bot: login failed")
)

// StatusError is a non-2xx response. The Reply returned with it still holds
// whatever the body said.
type StatusError struct {
	Status int
	// Method and Path of the request that failed (no host or query), for
	// explaining a 404 or 405.
	Method, Path string
}

func (e *StatusError) Error() string { return fmt.Sprintf("bot: HTTP %d", e.Status) }

// Bot is a parsed, ready-to-use bot config.
type Bot struct {
	typ      string
	headers  map[string]string
	start    *Step
	say      *Step
	end      *Step
	resp     ResponseSpec
	timeout  time.Duration
	maxTurns int
	system   string
	client   *http.Client
	auth     *Auth
	// secrets are the ${NAME} values the config used, redacted from replies.
	secrets []string
	// websocket only: the URL to dial.
	wsURL string
	// sayDefault: an http bot whose config sets no say step, so it gets the
	// default body (and the check may look for another, request.go).
	sayDefault bool
}

// New parses a bot_config. Secrets are resolved here, once.
func New(raw json.RawMessage, opts Options) (*Bot, error) {
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, errors.New("bot: config must be a JSON object")
	}
	if _, ok := tree.(map[string]any); !ok {
		return nil, errors.New("bot: config must be a JSON object")
	}
	missing, found := map[string]bool{}, map[string]string{}
	tree = expandEnv(tree, opts.Env, missing, found)
	if len(missing) > 0 {
		return nil, fmt.Errorf("bot: config uses %s, which isn't set", missingList(missing))
	}
	expanded, _ := json.Marshal(tree)
	var cfg Config
	if err := json.Unmarshal(expanded, &cfg); err != nil {
		return nil, fmt.Errorf("bot: invalid config: %w", err)
	}

	b := &Bot{
		headers:  cfg.Headers,
		resp:     cfg.Response,
		timeout:  defaultTimeout,
		maxTurns: defaultMaxTurns,
	}
	if cfg.TimeoutS > 0 {
		b.timeout = min(time.Duration(cfg.TimeoutS*float64(time.Second)), maxTimeout)
	}
	if cfg.MaxTurns > 0 {
		b.maxTurns = cfg.MaxTurns
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if opts.DenyPrivateNetworks {
		transport = guardedTransport()
	}
	b.client = &http.Client{Transport: transport}
	for _, v := range found {
		if len(v) >= minRedact {
			b.secrets = append(b.secrets, v)
		}
	}

	b.typ = cmpOr(cfg.Type, cfg.Adapter, "http")
	switch b.typ {
	case "http":
		if err := b.setupHTTP(cfg); err != nil {
			return nil, err
		}
	case "chat_completions":
		if err := b.setupChat(cfg); err != nil {
			return nil, err
		}
	case "websocket":
		if err := b.setupWS(cfg); err != nil {
			return nil, err
		}
	case "command":
		return nil, ErrCommandAdapter
	default:
		return nil, fmt.Errorf(`bot: unknown type %q (http, chat_completions, websocket, command)`, b.typ)
	}
	if cfg.Auth != nil {
		if cfg.Auth.Login == nil {
			return nil, errors.New("bot: auth needs a login request")
		}
		b.auth = cfg.Auth
		if b.typ != "websocket" { // a WebSocket URL can't take a login request
			b.auth.Login.URL = cmpOr(b.auth.Login.URL, cfg.URL)
		}
		if err := checkURL(b.auth.Login.URL); err != nil {
			return nil, fmt.Errorf("bot: auth.login: %w", err)
		}
	}
	return b, nil
}

func (b *Bot) setupHTTP(cfg Config) error {
	b.start, b.end = cfg.Start, cfg.End
	b.say = cfg.Say
	if b.say == nil {
		// The minimal config the web form stores: {"type": "http", "url": ...}.
		b.say = &Step{Body: map[string]any{"message": "{{message}}", "history": "{{history}}", "session": "{{session}}"}}
		b.sayDefault = true
	}
	for name, s := range map[string]*Step{"start": b.start, "say": b.say, "end": b.end} {
		if s == nil {
			continue
		}
		s.URL = cmpOr(s.URL, cfg.URL)
		if err := checkURL(s.URL); err != nil {
			return fmt.Errorf("bot: %s: %w", name, err)
		}
	}
	return nil
}

func (b *Bot) setupChat(cfg Config) error {
	if err := checkURL(cfg.URL); err != nil {
		return fmt.Errorf("bot: %w", err)
	}
	endpoint := strings.TrimRight(cfg.URL, "/")
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	body := maps.Clone(cfg.Params)
	if body == nil {
		body = map[string]any{}
	}
	if cfg.Model != "" {
		body["model"] = cfg.Model
	}
	body["messages"] = "{{messages}}"
	if _, set := body["stream"]; !set {
		body["stream"] = true // so time to first word is measured as users feel it
	}
	b.say = &Step{URL: endpoint, Body: body}
	b.system = cfg.System
	if b.resp.Reply == "" {
		b.resp.Reply = "choices[0].message.content"
	}
	return nil
}

func checkURL(raw string) error {
	if raw == "" {
		return errors.New("url is required")
	}
	u, err := url.Parse(placeholder.ReplaceAllString(raw, "x"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("url must be an absolute http or https URL, got %q", raw)
	}
	return nil
}

func cmpOr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// Type is "http", "chat_completions" or "websocket".
func (b *Bot) Type() string { return b.typ }

// MaxTurns caps persona turns per conversation (max_turns, default 20).
func (b *Bot) MaxTurns() int { return b.maxTurns }

// Message is one entry of {{history}}: role "user" (the persona) or
// "assistant" (the bot).
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Reply is what the bot said in response to one request.
type Reply struct {
	Text    string   // Lines joined with spaces
	Lines   []string // values found at response.reply
	Ended   string   // label from response.ends when the bot closed the conversation
	Notes   []string // labels from response.notes
	Status  int      // HTTP status, 0 if no response arrived
	Latency time.Duration
	Raw     string // response body, cut to 4 KB, for debugging paths
	// ReplyPath is where the reply was found when the config set no path
	// and Humbug picked one (e.g. "reply"); "" otherwise.
	ReplyPath string
	// Streamed replies only: the events read, and when the first text came.
	Events       int
	FirstLatency time.Duration
}

// FirstWordMS is FirstLatency in milliseconds for JSON, nil when the reply
// wasn't streamed.
func (r *Reply) FirstWordMS() *int64 {
	if r == nil || r.FirstLatency <= 0 {
		return nil
	}
	ms := r.FirstLatency.Milliseconds()
	return &ms
}

// Conversation is one persona's chat with the bot. It is not safe for
// concurrent use.
type Conversation struct {
	bot     *Bot
	client  *http.Client // the bot's transport with this conversation's cookies
	run     string
	caller  string
	session string
	turns   int
	history []Message
	over    string
	closed  bool

	token    string
	expires  time.Time // zero when the login gave no lifetime
	login    *Reply    // the last login's reply
	redacted []string  // secret values and tokens to hide

	ws *wsConn // websocket only: the open connection
}

// Open starts a conversation. run names it (for {{run}}); caller is the
// {{caller}} id, defaulting to run. When the config has a start step it is
// sent and its reply (the bot's greeting, if any) returned; otherwise a
// random {{session}} is made up and the reply is nil. The conversation is
// returned even when start fails, so it can still be ended.
func (b *Bot) Open(ctx context.Context, run, caller string) (*Conversation, *Reply, error) {
	jar, _ := cookiejar.New(nil)
	c := &Conversation{bot: b, run: run, caller: cmpOr(caller, run), redacted: b.secrets,
		client: &http.Client{Transport: b.client.Transport, Jar: jar}}
	if b.auth != nil {
		if err := c.logIn(ctx); err != nil {
			c.closed = true // nothing to end: we never got in
			return c, nil, err
		}
	}
	if b.typ == "websocket" {
		reply, err := c.openWS(ctx)
		return c, reply, err
	}
	if b.start == nil {
		c.session = randomID()
		return c, nil, nil
	}
	reply, err := c.send(ctx, b.start, "")
	return c, reply, err
}

// Say sends one persona turn and returns the bot's reply. A *StatusError
// comes with a non-nil Reply.
func (c *Conversation) Say(ctx context.Context, message string) (*Reply, error) {
	if c.bot.typ == "websocket" && !c.closed {
		c.drainWS()
	}
	switch {
	case c.closed:
		return nil, ErrClosed
	case c.over != "":
		return nil, fmt.Errorf("%w (%s)", ErrOver, c.over)
	case c.turns >= c.bot.maxTurns:
		return nil, fmt.Errorf("%w (%d)", ErrTurnCap, c.bot.maxTurns)
	case strings.TrimSpace(message) == "":
		return nil, errors.New("bot: empty message")
	}
	c.turns++
	c.history = append(c.history, Message{Role: "user", Content: message})
	if c.bot.typ == "websocket" {
		return c.sendWS(ctx, c.bot.say, message)
	}
	return c.send(ctx, c.bot.say, message)
}

// End closes the conversation, sending the end step when there is one and a
// session to close. Calling it again does nothing.
func (c *Conversation) End(ctx context.Context) error {
	_, err := c.close(ctx)
	return err
}

// close is End that also returns the end step's reply (nil when none was sent).
func (c *Conversation) close(ctx context.Context) (*Reply, error) {
	if c.closed {
		return nil, nil
	}
	c.closed = true
	if c.bot.typ == "websocket" {
		return nil, c.closeWS(ctx)
	}
	if c.bot.end == nil || c.session == "" {
		return nil, nil
	}
	return c.send(ctx, c.bot.end, "")
}

// History is the conversation so far.
func (c *Conversation) History() []Message { return slices.Clone(c.history) }

// Over is the response.ends label once the bot has ended the conversation.
func (c *Conversation) Over() string { return c.over }

// Turns is how many persona turns have been sent.
func (c *Conversation) Turns() int { return c.turns }

// Login is the reply to the conversation's last login, nil without auth.
func (c *Conversation) Login() *Reply { return c.login }

// logIn sends auth.login and keeps the token it returns.
func (c *Conversation) logIn(ctx context.Context) error {
	a := c.bot.auth
	start := time.Now()
	body, raw, status, err := c.bot.do(ctx, c.client, a.Login, c.vars(""))
	c.login = &Reply{Status: status, Latency: time.Since(start)}
	if a.Token != "" && body != nil {
		if found := getPath(body, a.Token); len(found) > 0 {
			c.token = strings.TrimSpace(toText(found[0]))
		}
		if c.token != "" {
			c.redacted = append(slices.Clone(c.redacted), c.token)
		}
	}
	c.login.Raw = c.redact(raw)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrLogin, strings.TrimPrefix(err.Error(), "bot: "))
	}
	if a.Token != "" && c.token == "" {
		return fmt.Errorf("%w: it answered, but no token was found at %q", ErrLogin, a.Token)
	}
	c.expires = time.Time{}
	if a.ExpiresIn != "" {
		if found := getPath(body, a.ExpiresIn); len(found) > 0 {
			if secs, ok := found[0].(float64); ok && secs > 0 {
				c.expires = time.Now().Add(time.Duration(secs * float64(time.Second)))
			}
		}
	}
	return nil
}

// redact hides secret values and tokens.
func (c *Conversation) redact(s string) string {
	for _, v := range c.redacted {
		if len(v) >= minRedact {
			s = strings.ReplaceAll(s, v, redacted)
		}
	}
	return s
}

func (c *Conversation) vars(message string) map[string]any {
	v := map[string]any{
		"run": c.run, "caller": c.caller, "session": c.session,
		"message": message, "turn": c.turns, "history": c.history,
		"token": c.token,
	}
	if c.bot.typ == "chat_completions" {
		msgs := make([]Message, 0, len(c.history)+1)
		if c.bot.system != "" {
			msgs = append(msgs, Message{Role: "system", Content: c.bot.system})
		}
		v["messages"] = append(msgs, c.history...)
	}
	return v
}

func (c *Conversation) send(ctx context.Context, step *Step, message string) (*Reply, error) {
	if c.bot.auth != nil && !c.expires.IsZero() && time.Now().After(c.expires.Add(-renewBefore)) {
		if err := c.logIn(ctx); err != nil {
			return &Reply{}, err
		}
	}
	start := time.Now()
	body, raw, status, err := c.bot.do(ctx, c.client, step, c.vars(message))
	if se, ok := errors.AsType[*StatusError](err); ok && se.Status == http.StatusUnauthorized && c.bot.auth != nil {
		// The session ran out: log in again and retry once.
		if lerr := c.logIn(ctx); lerr != nil {
			return &Reply{Status: status, Latency: time.Since(start), Raw: c.redact(raw)}, lerr
		}
		body, raw, status, err = c.bot.do(ctx, c.client, step, c.vars(message))
	}
	reply := &Reply{Status: status, Latency: time.Since(start), Raw: c.redact(raw)}
	if body == nil && err != nil {
		return reply, err
	}
	var session string
	if s, ok := body.(*stream); ok {
		reply.Lines, session, reply.Ended, reply.Notes, reply.FirstLatency = c.bot.readStream(s)
		reply.Events = len(s.events)
		reply.FirstLatency = min(reply.FirstLatency, reply.Latency)
	} else {
		reply.Lines, session, reply.Ended, reply.Notes, reply.ReplyPath = c.bot.read(body)
		if c.bot.resp.Reply != "" {
			reply.ReplyPath = ""
		}
	}
	c.apply(reply, session)
	return reply, err
}

// apply redacts a reply, sets its Text and records it on the conversation.
func (c *Conversation) apply(reply *Reply, session string) {
	for i, l := range reply.Lines {
		reply.Lines[i] = c.redact(l)
	}
	reply.Text = strings.Join(reply.Lines, " ")
	if session != "" {
		c.session = session
	}
	if reply.Text != "" {
		c.history = append(c.history, Message{Role: "assistant", Content: reply.Text})
	}
	if reply.Ended != "" {
		c.over = reply.Ended
	}
}

// do sends one filled-in request. body is the parsed response (JSON value or
// plain string), or nil when nothing arrived.
func (b *Bot) do(ctx context.Context, client *http.Client, step *Step, vars map[string]any) (body any, raw string, status int, err error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	ctx, stop := context.WithCancelCause(ctx) // a stalled stream stops with errStreamIdle
	defer stop(nil)

	var payload io.Reader
	if step.Body != nil {
		data, err := json.Marshal(fill(step.Body, vars))
		if err != nil {
			return nil, "", 0, fmt.Errorf("bot: encode request body: %w", err)
		}
		payload = bytes.NewReader(data)
	}
	target := fillURL(step.URL, vars)
	req, err := http.NewRequestWithContext(ctx, cmpOr(step.Method, http.MethodPost), target, payload)
	if err != nil {
		return nil, "", 0, fmt.Errorf("bot: build request: %w", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range b.headers {
		req.Header.Set(k, fillString(v, vars, nil))
	}
	for k, v := range step.Headers {
		req.Header.Set(k, fillString(v, vars, nil))
	}

	sent := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPrivateAddress):
			return nil, "", 0, fmt.Errorf("%w (%s)", ErrPrivateAddress, req.URL.Host)
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return nil, "", 0, fmt.Errorf("bot: timed out after %s", b.timeout)
		default:
			return nil, "", 0, fmt.Errorf("bot: can't reach %s: %w", req.URL.Host, err)
		}
	}
	defer resp.Body.Close()
	br := bufio.NewReader(io.LimitReader(resp.Body, maxResponseBytes))
	if isStream(resp.Header.Get("Content-Type"), br) {
		idle := b.streamIdle()
		timer := time.AfterFunc(idle, func() { stop(errStreamIdle) })
		defer timer.Stop()
		var rawBuf bytes.Buffer
		s, err := readSSE(br, b.resp.Stream, sent, func() { timer.Reset(idle) }, &rawBuf)
		raw = rawBuf.String()
		if len(raw) > maxRawBytes {
			raw = raw[:maxRawBytes]
		}
		if err != nil {
			if ierr := b.idleError(ctx); ierr != nil {
				err = ierr
			} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				err = fmt.Errorf("bot: timed out after %s", b.timeout)
			} else {
				err = fmt.Errorf("bot: read stream: %w", err)
			}
			return s, raw, resp.StatusCode, err
		}
		if resp.StatusCode/100 != 2 {
			return s, raw, resp.StatusCode, &StatusError{Status: resp.StatusCode, Method: req.Method, Path: req.URL.Path}
		}
		return s, raw, resp.StatusCode, nil
	}
	data, err := io.ReadAll(br)
	if err != nil {
		return nil, "", resp.StatusCode, fmt.Errorf("bot: read response: %w", err)
	}
	raw = string(data)
	if len(raw) > maxRawBytes {
		raw = raw[:maxRawBytes]
	}
	body = parse(data)
	if resp.StatusCode/100 != 2 {
		return body, raw, resp.StatusCode, &StatusError{Status: resp.StatusCode, Method: req.Method, Path: req.URL.Path}
	}
	return body, raw, resp.StatusCode, nil
}

// parse returns JSON as a decoded value, a blank body as an empty object and
// anything else as a plain string.
func parse(data []byte) any {
	if len(bytes.TrimSpace(data)) == 0 {
		return map[string]any{}
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data)
	}
	return v
}

// read maps a response to reply lines, a session id, an end label and notes.
func (b *Bot) read(body any) (lines []string, session, ended string, notes []string, replyPath string) {
	if s, ok := body.(string); ok {
		if s = strings.TrimSpace(s); s != "" {
			lines = []string{s}
		}
		return lines, "", "", nil, ""
	}
	replyPath = b.resp.Reply
	if replyPath == "" {
		replyPath = guessReplyPath(body)
	}
	for _, v := range getPath(body, replyPath) {
		if text := toText(v); strings.TrimSpace(text) != "" {
			lines = append(lines, text)
		}
	}
	if b.resp.Session != "" {
		if found := getPath(body, b.resp.Session); len(found) > 0 {
			session = toText(found[0])
		}
	} else {
		session = guessSession(body)
	}
	for _, path := range slices.Sorted(maps.Keys(b.resp.Ends)) {
		if anyTruthy(getPath(body, path)) {
			ended = b.resp.Ends[path]
			break
		}
	}
	if len(b.resp.Ends) == 0 {
		ended = guessEnded(body)
	}
	for _, path := range slices.Sorted(maps.Keys(b.resp.Notes)) {
		if found := getPath(body, path); anyTruthy(found) {
			notes = append(notes, strings.ReplaceAll(b.resp.Notes[path], "{value}", toText(found[0])))
		}
	}
	return lines, session, ended, notes, replyPath
}

// replyPaths are where JSON bots commonly put their answer, tried in order
// when the config sets no reply path.
var replyPaths = []string{
	"reply", "response", "answer", "output", "text", "message", "content",
	"choices[0].message.content",
	"data.reply", "data.response", "data.answer", "data.text", "data.message",
}

// guessReplyPath is the first of replyPaths holding a non-empty string in a
// JSON object, or "" (the whole body) when none does.
func guessReplyPath(body any) string {
	if _, ok := body.(map[string]any); !ok {
		return ""
	}
	for _, p := range replyPaths {
		if strings.TrimSpace(stringAt(body, p)) != "" {
			return p
		}
	}
	return ""
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
