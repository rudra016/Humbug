package bot

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A URL without the chat path: the bot only answers GET there (405), or
// nothing does (404). The check says which path to look at.
func TestPathProblem(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {})
	mux.HandleFunc("POST /chat", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"reply":"hi"}`)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for url, want := range map[string]string{
		srv.URL:              "The bot doesn't accept POST at / (HTTP 405). Check the URL's path",
		srv.URL + "/v1/chat": "Nothing answers at /v1/chat on the bot (HTTP 404).",
	} {
		res := Check(ctx, mustNew(t, `{"url":"`+url+`"}`, Options{}), "")
		if res.OK || !strings.HasPrefix(res.Problem, want) {
			t.Errorf("%s: %q", url, res.Problem)
		}
	}
	if res := Check(ctx, mustNew(t, `{"url":"`+srv.URL+`/chat"}`, Options{}), ""); !res.OK {
		t.Errorf("right path: %+v", res)
	}
	// The query string (which may hold a key) never shows up in the sentence.
	res := Check(ctx, mustNew(t, `{"url":"`+srv.URL+`/nope?key=s3cret"}`, Options{}), "")
	if strings.Contains(res.Problem, "s3cret") || !strings.Contains(res.Problem, "/nope") {
		t.Errorf("query leaked or path missing: %q", res.Problem)
	}
}
