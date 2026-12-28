package gemini

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type modelLimits struct {
	once  sync.Once
	input int
}

// inputLimit looks up metadata for the native Gemini API once per client.
// Other OpenAI-compatible endpoints may not expose Gemini's model API.
func (c Client) inputLimit(ctx context.Context) int {
	if c.limits == nil {
		return 0
	}
	c.limits.once.Do(func() {
		u, err := url.Parse(c.url)
		if err != nil || u.Scheme != "https" || u.Host != "generativelanguage.googleapis.com" {
			return
		}
		version := ""
		switch u.Path {
		case "/v1beta/openai/chat/completions":
			version = "v1beta"
		case "/v1/openai/chat/completions":
			version = "v1"
		default:
			return
		}
		model := strings.TrimPrefix(c.model, "models/")
		if model == "" || strings.ContainsAny(model, "/?#") {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			"https://generativelanguage.googleapis.com/"+version+"/models/"+url.PathEscape(model), nil)
		if err != nil {
			return
		}
		req.Header.Set("x-goog-api-key", c.key)
		client := c.http
		if client == nil {
			client = http.DefaultClient
		}
		res, err := client.Do(req)
		if err != nil {
			return
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return
		}
		var metadata struct {
			InputTokenLimit int `json:"inputTokenLimit"`
		}
		if json.NewDecoder(res.Body).Decode(&metadata) == nil && metadata.InputTokenLimit > 0 {
			c.limits.input = metadata.InputTokenLimit
		}
	})
	return c.limits.input
}
