package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"kite/internal/core"
)

const embeddingBaseURL = "https://generativelanguage.googleapis.com/v1beta/models/"

// EmbeddingClient calls Gemini's text embedding API.
type EmbeddingClient struct {
	key     string
	model   string
	baseURL string
	http    *http.Client
}

var _ core.Embedder = EmbeddingClient{}

// EmbeddingFromEnv configures the embedding model independently of the chat model.
func EmbeddingFromEnv() (EmbeddingClient, error) {
	key := os.Getenv("API_KEY")
	model := strings.TrimPrefix(os.Getenv("EMBEDDING_MODEL_NAME"), "models/")
	if key == "" {
		return EmbeddingClient{}, errors.New("set API_KEY in .env")
	}
	if model == "" {
		model = "gemini-embedding-001"
	}
	for _, r := range model {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return EmbeddingClient{}, errors.New("invalid embedding model name")
		}
	}
	return EmbeddingClient{
		key: key, model: model, baseURL: embeddingBaseURL,
		http: &http.Client{Timeout: requestTimeout()},
	}, nil
}

// Embed generates one vector for the supplied text.
func (c EmbeddingClient) Embed(ctx context.Context, text string) (core.Embedding, error) {
	if strings.TrimSpace(text) == "" {
		return core.Embedding{}, errors.New("embedding text is empty")
	}
	body, err := json.Marshal(map[string]any{
		"model": "models/" + c.model,
		"content": map[string]any{
			"parts": []map[string]string{{"text": text}},
		},
	})
	if err != nil {
		return core.Embedding{}, fmt.Errorf("encode embedding request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+c.model+":embedContent", bytes.NewReader(body))
	if err != nil {
		return core.Embedding{}, fmt.Errorf("create embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	client := c.http
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return core.Embedding{}, fmt.Errorf("request embedding: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return core.Embedding{}, &APIError{Status: res.StatusCode, Message: strings.TrimSpace(string(detail))}
	}
	var reply struct {
		Embedding struct {
			Values []float64 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
		return core.Embedding{}, fmt.Errorf("decode embedding: %w", err)
	}
	if len(reply.Embedding.Values) == 0 {
		return core.Embedding{}, errors.New("model returned an empty embedding")
	}
	return core.Embedding{Model: c.model, Values: reply.Embedding.Values}, nil
}
