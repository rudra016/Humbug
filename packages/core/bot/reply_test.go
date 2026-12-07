package bot

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReplyPathGuess(t *testing.T) {
	cases := map[string]struct {
		body, cfgReply, want, path string
	}{
		"pakkit":       {`{"actions":[],"handoff":false,"reply":"Your order number, please?","session":"s1"}`, "", "Your order number, please?", "reply"},
		"nested":       {`{"data":{"answer":"Paid."},"ok":true}`, "", "Paid.", "data.answer"},
		"openai shape": {`{"choices":[{"message":{"content":"Hi"}}]}`, "", "Hi", "choices[0].message.content"},
		"empty reply":  {`{"reply":"","message":"Fallback text"}`, "", "Fallback text", "message"},
		"no known key": {`{"foo":"bar"}`, "", `{"foo":"bar"}`, ""},
		"path set":     {`{"reply":"no","out":{"say":"yes"}}`, "out.say", "yes", ""},
		"plain text":   {`Just text`, "", "Just text", ""},
		"array body":   {`["a","b"]`, "", `["a","b"]`, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, c.body) }))
			defer srv.Close()
			cfg := `{"url":"` + srv.URL + `"}`
			if c.cfgReply != "" {
				cfg = `{"url":"` + srv.URL + `","response":{"reply":"` + c.cfgReply + `"}}`
			}
			conv, _, _ := mustNew(t, cfg, Options{}).Open(ctx, "r", "")
			reply, err := conv.Say(ctx, "hi")
			if err != nil || reply.Text != c.want || reply.ReplyPath != c.path {
				t.Errorf("reply %q path %q, err %v", reply.Text, reply.ReplyPath, err)
			}
		})
	}
	// The check step reports the path it found.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"reply":"Hello"}`) }))
	defer srv.Close()
	res := Check(ctx, mustNew(t, `{"url":"`+srv.URL+`"}`, Options{}), "")
	if !res.OK || res.Steps[0].Reply != "Hello" || res.Steps[0].ReplyPath != "reply" {
		t.Errorf("check = %+v", res)
	}
}
