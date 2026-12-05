package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// retryBase is the first backoff delay; each retry doubles it (with jitter),
// up to retryCap. A Retry-After header wins when present. Tests shrink it.
var (
	retryBase = 500 * time.Millisecond
	retryCap  = 8 * time.Second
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

// post sends body to url and decodes a 2xx response into out. errMessage pulls
// a readable message out of an error body.
func (c *jsonClient) post(ctx context.Context, url string, headers map[string]string, body, out any, errMessage func([]byte) string) error {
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
		apiErr := &APIError{Family: c.family, StatusCode: resp.StatusCode, Message: errMessage(data)}
		if apiErr.Retryable() && attempt < c.maxRetries {
			if err := sleep(ctx, backoff(attempt, resp.Header.Get("Retry-After"))); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
}

func backoff(attempt int, retryAfter string) time.Duration {
	if secs, err := strconv.ParseFloat(retryAfter, 64); err == nil && secs >= 0 {
		return min(time.Duration(secs*float64(time.Second)), retryCap)
	}
	d := min(retryBase<<attempt, retryCap)
	return d/2 + rand.N(d/2+1)
}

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
