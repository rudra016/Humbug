package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// ErrKeyRejected: the provider refused the key (401 or 403).
var ErrKeyRejected = errors.New("llm: the provider rejected the key")

// ListModels checks a key with the cheapest call each provider has, listing
// the models it can use. Errors wrap ErrKeyRejected or ErrQuota when they are
// that, and say so plainly otherwise. baseURL may be empty.
func ListModels(ctx context.Context, f Family, apiKey, baseURL string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	switch f {
	case Anthropic:
		opts := []option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(1)}
		if baseURL != "" {
			opts = append(opts, option.WithBaseURL(baseURL))
		}
		client := anthropic.NewClient(opts...)
		page, err := client.Models.List(ctx, anthropic.ModelListParams{})
		if err != nil {
			var apiErr *anthropic.Error
			if errors.As(err, &apiErr) {
				return nil, keyError(f, apiErr.StatusCode, apiErr.Error(), false)
			}
			return nil, fmt.Errorf("llm: could not reach %s: %w", f, err)
		}
		var ids []string
		for _, m := range page.Data {
			ids = append(ids, m.ID)
		}
		return sorted(ids), nil
	case OpenAI, Groq:
		base := map[Family]string{OpenAI: openAIBaseURL, Groq: groqBaseURL}[f]
		if baseURL != "" {
			base = strings.TrimRight(baseURL, "/")
		}
		var out struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := getJSON(ctx, f, base+"/models", map[string]string{"Authorization": "Bearer " + apiKey}, &out); err != nil {
			return nil, err
		}
		var ids []string
		for _, m := range out.Data {
			ids = append(ids, m.ID)
		}
		return sorted(ids), nil
	case Gemini:
		base := geminiBaseURL
		if baseURL != "" {
			base = strings.TrimRight(baseURL, "/")
		}
		var out struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := getJSON(ctx, f, base+"/models?pageSize=1000", map[string]string{"x-goog-api-key": apiKey}, &out); err != nil {
			return nil, err
		}
		var ids []string
		for _, m := range out.Models {
			ids = append(ids, strings.TrimPrefix(m.Name, "models/"))
		}
		return sorted(ids), nil
	}
	return nil, fmt.Errorf("llm: unknown family %q", f)
}

func getJSON(ctx context.Context, f Family, url string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("llm: could not reach %s: %w", f, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("llm: could not read the %s answer: %w", f, err)
	}
	if resp.StatusCode/100 != 2 {
		info := parseError(data)
		return keyError(f, resp.StatusCode, info.message, info.quota)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("llm: decode %s answer: %w", f, err)
	}
	return nil
}

func keyError(f Family, status int, message string, quota bool) error {
	apiErr := &APIError{Family: f, StatusCode: status, Message: message, Quota: quota}
	switch {
	case status == 401 || status == 403 || (f == Gemini && status == 400 && strings.Contains(message, "API key")):
		return fmt.Errorf("%w: %w", ErrKeyRejected, apiErr)
	case quota || status == 429:
		return fmt.Errorf("%w: %w", ErrQuota, apiErr)
	}
	return apiErr
}

func sorted(ids []string) []string {
	if ids == nil {
		ids = []string{}
	}
	sort.Strings(ids)
	return ids
}
