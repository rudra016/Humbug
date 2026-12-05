package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// retryBase is the first backoff delay; each retry doubles it (with jitter),
// up to retryCap. A delay the server asks for (Retry-After, or Gemini's
// RetryInfo) wins, up to serverDelayCap; asked to wait longer, we give up.
// Tests shrink them.
var (
	retryBase      = 500 * time.Millisecond
	retryCap       = 8 * time.Second
	serverDelayCap = 60 * time.Second
)

const maxResponseBytes = 10 << 20

// jsonClient posts JSON with retries. The OpenAI and Gemini models use it; the
// Anthropic SDK has its own.
type jsonClient struct {
	family     Family
	http       *http.Client
	maxRetries int
}

func newJSONClient(cfg Config) *jsonClient {
	return &jsonClient{family: cfg.Family, http: &http.Client{Timeout: cfg.Timeout}, maxRetries: cfg.MaxRetries}
}

// post sends body to url and decodes a 2xx response into out.
func (c *jsonClient) post(ctx context.Context, url string, headers map[string]string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("llm: encode %s request: %w", c.family, err)
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
		if err != nil {
			return fmt.Errorf("llm: %s request: %w", c.family, err)
		}
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < c.maxRetries {
				if err := sleep(ctx, backoff(attempt, "")); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("llm: %s request failed: %w", c.family, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		resp.Body.Close()

		if resp.StatusCode/100 == 2 && readErr == nil {
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("llm: decode %s response: %w", c.family, err)
			}
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("llm: read %s response: %w", c.family, readErr)
		}
		info := parseError(data)
		apiErr := &APIError{Family: c.family, StatusCode: resp.StatusCode, Message: info.message, Quota: info.quota, Transient: info.retry}
		if apiErr.Retryable() && attempt < c.maxRetries {
			wait, ok := retryWait(attempt, resp.Header.Get("Retry-After"), info.retryAfter)
			if !ok {
				return apiErr // the server wants us gone for longer than a job should wait
			}
			if err := sleep(ctx, wait); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
}

func backoff(attempt int, retryAfter string) time.Duration {
	d, _ := retryWait(attempt, retryAfter, 0)
	return d
}

// retryWait is how long to wait before the next attempt: what the server
// asked for (header, else body), else exponential backoff with jitter. ok is
// false when the server asks for more than serverDelayCap.
func retryWait(attempt int, header string, fromBody time.Duration) (time.Duration, bool) {
	asked := fromBody
	if secs, err := strconv.ParseFloat(header, 64); err == nil && secs >= 0 {
		asked = time.Duration(secs * float64(time.Second))
	}
	if asked > 0 {
		return asked, asked <= serverDelayCap
	}
	d := min(retryBase<<attempt, retryCap)
	return d/2 + rand.N(d/2+1), true
}

type errorInfo struct {
	message    string
	retryAfter time.Duration
	quota      bool
	retry      bool // a failure worth retrying despite its status (Groq's json_validate_failed)
}

// parseError reads the {"error": {...}} body OpenAI and Gemini share: the
// message, Gemini's RetryInfo delay, and whether the key is out of quota
// (OpenAI's insufficient_quota; a Gemini per-day quota).
func parseError(data []byte) errorInfo {
	var e struct {
		Error struct {
			Message string          `json:"message"`
			Code    json.RawMessage `json:"code"`
			Type    string          `json:"type"`
			Details []struct {
				Type       string `json:"@type"`
				RetryDelay string `json:"retryDelay"`
				Violations []struct {
					QuotaID string `json:"quotaId"`
				} `json:"violations"`
			} `json:"details"`
		} `json:"error"`
	}
	info := errorInfo{message: bodyMessage(data)}
	if json.Unmarshal(data, &e) != nil {
		return info
	}
	var code string
	_ = json.Unmarshal(e.Error.Code, &code)
	if code == "insufficient_quota" || e.Error.Type == "insufficient_quota" {
		info.quota = true
	}
	// Groq: a model that can't hold the JSON schema says json_validate_failed
	// (400); the next sample usually can. Its 429s say "try again in 6.9s" in
	// the message, and a per-day limit won't lift within a job.
	if code == "json_validate_failed" {
		info.retry = true
	}
	if m := tryAgainRe.FindStringSubmatch(e.Error.Message); m != nil {
		if dur, err := time.ParseDuration(m[1]); err == nil {
			info.retryAfter = dur
		}
	}
	if strings.Contains(e.Error.Message, "per day (") {
		info.quota = true
	}
	for _, d := range e.Error.Details {
		switch {
		case strings.HasSuffix(d.Type, "google.rpc.RetryInfo"):
			if dur, err := time.ParseDuration(d.RetryDelay); err == nil {
				info.retryAfter = dur
			}
		case strings.HasSuffix(d.Type, "google.rpc.QuotaFailure"):
			for _, v := range d.Violations {
				if strings.Contains(v.QuotaID, "PerDay") {
					info.quota = true
				}
			}
		}
	}
	return info
}

var tryAgainRe = regexp.MustCompile(`try again in ([0-9.]+(?:ms|s|m))`)

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// bodyMessage reads {"error": {"message": ...}}, the shape OpenAI and Gemini
// both use, and falls back to the raw body.
func bodyMessage(data []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	if len(data) > 500 {
		data = data[:500]
	}
	return string(bytes.TrimSpace(data))
}
