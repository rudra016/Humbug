package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const geminiOK = `{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":1}}`

func gemini429(retryDelay, quotaID string) string {
	return `{"error":{"code":429,"message":"You exceeded your current quota, please check your plan and billing details.","status":"RESOURCE_EXHAUSTED","details":[
		{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaMetric":"generativelanguage.googleapis.com/generate_content_free_tier_requests","quotaId":"` + quotaID + `"}]},
		{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"` + retryDelay + `"}]}}`
}

// scripted answers each request with the next (status, body); the last repeats.
func scripted(t *testing.T, steps ...[2]string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := min(int(n.Add(1))-1, len(steps)-1)
		w.Header().Set("Content-Type", "application/json")
		if steps[i][0] == "429" {
			w.WriteHeader(http.StatusTooManyRequests)
		}
		_, _ = w.Write([]byte(steps[i][1]))
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func retrying(t *testing.T, family Family, url string) Model {
	t.Helper()
	m, err := New(Config{Family: family, Model: "m", APIKey: "k", BaseURL: url, Timeout: 5 * time.Second, MaxRetries: 3})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestGeminiRateLimitWaitsRetryDelay(t *testing.T) {
	srv, n := scripted(t, [2]string{"429", gemini429("0.05s", "GenerateRequestsPerMinutePerProjectPerModel-FreeTier")}, [2]string{"200", geminiOK})
	start := time.Now()
	resp, err := retrying(t, Gemini, srv.URL).Complete(context.Background(), conversation, Options{})
	if err != nil || resp.Text != "ok" || n.Load() != 2 {
		t.Fatalf("resp %v, err %v, %d requests", resp, err, n.Load())
	}
	if waited := time.Since(start); waited < 50*time.Millisecond {
		t.Errorf("retried after %v, before the 50ms retryDelay", waited)
	}
}

func TestGeminiDailyQuotaIsNotRetried(t *testing.T) {
	srv, n := scripted(t, [2]string{"429", gemini429("0.01s", "GenerateRequestsPerDayPerProjectPerModel-FreeTier")})
	_, err := retrying(t, Gemini, srv.URL).Complete(context.Background(), conversation, Options{})
	if !errors.Is(err, ErrQuota) || n.Load() != 1 || !strings.Contains(err.Error(), "gemini key is out of quota") {
		t.Fatalf("err %v after %d requests", err, n.Load())
	}
}

func TestLongRetryDelayGivesUp(t *testing.T) {
	srv, n := scripted(t, [2]string{"429", gemini429("120s", "GenerateRequestsPerMinutePerProjectPerModel-FreeTier")})
	start := time.Now()
	_, err := retrying(t, Gemini, srv.URL).Complete(context.Background(), conversation, Options{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || errors.Is(err, ErrQuota) || n.Load() != 1 || time.Since(start) > time.Second {
		t.Fatalf("err %v after %d requests in %v", err, n.Load(), time.Since(start))
	}
}

func TestOpenAIInsufficientQuota(t *testing.T) {
	srv, n := scripted(t, [2]string{"429", `{"error":{"message":"You exceeded your current quota.","type":"insufficient_quota","code":"insufficient_quota"}}`})
	_, err := retrying(t, OpenAI, srv.URL).Complete(context.Background(), conversation, Options{})
	if !errors.Is(err, ErrQuota) || n.Load() != 1 {
		t.Fatalf("err %v after %d requests", err, n.Load())
	}
}

type slowModel struct{ cur, peak atomic.Int32 }

func (s *slowModel) Family() Family { return Gemini }
func (s *slowModel) Name() string   { return "slow" }
func (s *slowModel) Complete(ctx context.Context, _ []Message, _ Options) (*Response, error) {
	c := s.cur.Add(1)
	defer s.cur.Add(-1)
	for p := s.peak.Load(); c > p && !s.peak.CompareAndSwap(p, c); p = s.peak.Load() {
	}
	time.Sleep(10 * time.Millisecond)
	return &Response{Text: "ok"}, nil
}

func TestLimitSharesOneCapPerKey(t *testing.T) {
	inner := &slowModel{}
	key := "ws-" + t.Name()
	a, b := Limit(inner, key, 2), Limit(inner, key, 5) // the first cap wins
	done := make(chan struct{})
	for i := range 8 {
		m := a
		if i%2 == 1 {
			m = b
		}
		go func() {
			_, _ = m.Complete(context.Background(), nil, Options{})
			done <- struct{}{}
		}()
	}
	for range 8 {
		<-done
	}
	if p := inner.peak.Load(); p != 2 {
		t.Errorf("peak concurrency %d, want 2", p)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if Limit(inner, "other", 0) != Model(inner) {
		t.Error("n <= 0 should not wrap")
	}
	if _, err := Limit(&blocked{}, key+"-full", 1).Complete(ctx, nil, Options{}); err != nil && !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled wait: %v", err)
	}
}

type blocked struct{ slowModel }

func TestGroqErrors(t *testing.T) {
	limited := parseError([]byte(`{"error":{"message":"Rate limit reached for model ` + "`qwen/qwen3.8-27b`" + ` on tokens per minute (TPM): Limit 8000, Used 7685, Requested 1337. Please try again in 7.665s. Need more tokens?","type":"tokens","code":"rate_limit_exceeded"}}`))
	if limited.quota || limited.retryAfter != 7665*time.Millisecond {
		t.Errorf("per-minute limit: %+v", limited)
	}
	daily := parseError([]byte(`{"error":{"message":"Rate limit reached on tokens per day (TPD): Limit 200000. Please try again in 12m3s.","code":"rate_limit_exceeded"}}`))
	if !daily.quota {
		t.Errorf("per-day limit: %+v", daily)
	}
	badJSON := parseError([]byte(`{"error":{"message":"Failed to generate JSON. Please adjust your prompt.","type":"invalid_request_error","code":"json_validate_failed"}}`))
	if !badJSON.retry || !(&APIError{StatusCode: 400, Transient: badJSON.retry}).Retryable() {
		t.Errorf("json_validate_failed: %+v", badJSON)
	}
	if (&APIError{StatusCode: 400}).Retryable() {
		t.Error("a plain 400 is not retryable")
	}
}
