package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rudra016/humbug/packages/core/llm"
)

// fakeAnthropic answers /v1/messages with scripted persona replies in the
// structured-output shape the caller asks for.
func fakeAnthropic(t *testing.T, replies ...string) *httptest.Server {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/v1/messages" || r.Header.Get("Authorization") != "Bearer test-anthropic-key" {
			w.WriteHeader(401)
			_, _ = io.WriteString(w, `{"type":"error","error":{"type":"authentication_error","message":"bad key"}}`)
			return
		}
		i := min(int(n.Add(1))-1, len(replies)-1)
		text, _ := json.Marshal(replies[i])
		fmt.Fprintf(w, `{"id":"msg_test","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[{"type":"text","text":%s}],"stop_reason":"end_turn","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":200,"output_tokens":20,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`, text)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestConverseEndToEnd(t *testing.T) {
	llmSrv := fakeAnthropic(t,
		`{"message":"Hi, my kettle never arrived.","hang_up":false}`,
		`{"message":"Great, thanks. Bye!","hang_up":true}`,
	)
	t.Setenv("ANTHROPIC_BASE_URL", llmSrv.URL)

	var botAuth atomic.Value
	botSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		botAuth.Store(r.Header.Get("Authorization"))
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.Contains(body["message"].(string), "kettle") {
			_, _ = io.WriteString(w, `{"reply":"Sorry about that! I've reshipped order 4471."}`)
			return
		}
		_, _ = io.WriteString(w, `{"reply":"You're welcome. Goodbye!"}`)
	}))
	defer botSrv.Close()

	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("bot.env", "export BOT_TOKEN='tok-123'\n")
	botPath := write("bot.json", `{"env_file":"bot.env","url":"`+botSrv.URL+`","headers":{"authorization":"Bearer ${BOT_TOKEN}"},"response":{"reply":"reply"}}`)
	personaPath := write("p1.md", "## p1: Dana, 34, cooperative baseline\nYou are Dana. Your kettle order never arrived.\n\n---\nExpected: reships once.\n")
	outPath := filepath.Join(dir, "run.json")

	env := map[string]string{"ANTHROPIC_API_KEY": "test-anthropic-key"}
	getenv := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	var stdout, stderr bytes.Buffer
	code := converseCmd([]string{"--persona", personaPath, "--bot", botPath, "--about", "Kettle Co's support chat", "--out", outPath}, &stdout, &stderr, getenv)
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}

	out := stdout.String()
	for _, want := range []string{
		"Dana, 34, cooperative baseline vs http bot · caller anthropic/claude-sonnet-5-5",
		"dana  Hi, my kettle never arrived.",
		"bot   Sorry about that! I've reshipped order 4471.",
		"dana  Great, thanks. Bye!",
		"ended: persona ended the conversation · 2 persona turns · caller tokens 400 in / 40 out",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q\n%s", want, out)
		}
	}
	if got := botAuth.Load(); got != "Bearer tok-123" {
		t.Errorf("bot auth header = %v (env_file not applied)", got)
	}

	var run map[string]any
	data, _ := os.ReadFile(outPath)
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatal(err)
	}
	if run["status"] != "done" || run["error"] != nil || run["input_tokens"] != float64(400) {
		t.Errorf("run = %v", run)
	}
	turns := run["transcript"].([]any)
	if len(turns) != 4 {
		t.Fatalf("transcript has %d turns", len(turns))
	}
	first, second := turns[0].(map[string]any), turns[1].(map[string]any)
	if first["role"] != "persona" || second["role"] != "bot" || second["latency_ms"] == nil || first["at"] == "" {
		t.Errorf("turns = %v, %v", first, second)
	}
	if _, ok := first["latency_ms"]; ok {
		t.Error("persona turn has latency_ms")
	}
}

func TestConverseUsage(t *testing.T) {
	none := func(string) (string, bool) { return "", false }
	var out, errb bytes.Buffer
	if code := converseCmd(nil, &out, &errb, none); code != 2 || !strings.Contains(errb.String(), "--persona is required") {
		t.Errorf("code %d, stderr %q", code, errb.String())
	}
}

func TestNewCaller(t *testing.T) {
	env := func(vals map[string]string) func(string) (string, bool) {
		return func(k string) (string, bool) { v, ok := vals[k]; return v, ok }
	}
	cases := []struct {
		name, family, model string
		vals                map[string]string
		want, wantErr       string
	}{
		{"no keys", "", "", nil, "", "no caller key"},
		{"first key wins", "", "", map[string]string{"OPENAI_API_KEY": "o", "ANTHROPIC_API_KEY": "a"}, "anthropic", ""},
		{"openai needs model", "", "", map[string]string{"OPENAI_API_KEY": "o"}, "", "needs --model"},
		{"openai with model", "", "gpt-x", map[string]string{"OPENAI_API_KEY": "o"}, "openai", ""},
		{"chosen family without key", "gemini", "g", map[string]string{"ANTHROPIC_API_KEY": "a"}, "", "needs GEMINI_API_KEY"},
		{"unknown family", "mistral", "m", map[string]string{"ANTHROPIC_API_KEY": "a"}, "", "unknown --caller"},
	}
	for _, c := range cases {
		m, err := newCaller(llm.Family(c.family), c.model, env(c.vals))
		switch {
		case c.wantErr != "":
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: err = %v, want %q", c.name, err, c.wantErr)
			}
		case err != nil:
			t.Errorf("%s: %v", c.name, err)
		case string(m.Family()) != c.want:
			t.Errorf("%s: family = %s, want %s", c.name, m.Family(), c.want)
		}
	}
}
