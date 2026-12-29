package embedding_test

import (
	"context"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"kite/internal/adapter/gemini"
)

func TestLiveEmbedding(t *testing.T) {
	if os.Getenv("KITE_LIVE_EMBEDDING_TEST") != "1" {
		t.Skip("set KITE_LIVE_EMBEDDING_TEST=1 to make a real embedding request")
	}

	// Use the same local configuration as Kite, without overriding the environment.
	if data, err := os.ReadFile("../../../.env"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			key = strings.TrimSpace(key)
			if ok && key != "" && os.Getenv(key) == "" {
				t.Setenv(key, strings.TrimSpace(value))
			}
		}
	}
	if os.Getenv("EMBEDDING_MODEL_NAME") == "" {
		t.Setenv("EMBEDDING_MODEL_NAME", "gemini-embedding-001")
	}

	client, err := gemini.EmbeddingFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	const text = "Kite uses SQLite for local memory storage."
	embedding, err := client.Embed(ctx, text)
	if err != nil {
		t.Fatal(err)
	}
	if embedding.Model == "" || len(embedding.Values) == 0 {
		t.Fatal("missing model or vector")
	}
	var squaredNorm float64
	for _, value := range embedding.Values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatal("vector contains a non-finite value")
		}
		squaredNorm += value * value
	}
	if squaredNorm == 0 {
		t.Fatal("vector contains only zeros")
	}
	n := min(8, len(embedding.Values))
	t.Logf("Model: %s", embedding.Model)
	t.Logf("Dimensions: %d", len(embedding.Values))
	t.Logf("First %d values: %v", n, embedding.Values[:n])
	t.Logf("Vector norm: %.6f", math.Sqrt(squaredNorm))
}
