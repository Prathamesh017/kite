package memory_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"kite/internal/adapter/gemini"
	"kite/internal/core"
)

func TestLiveMemoryExtraction(t *testing.T) {
	if os.Getenv("KITE_LIVE_MEMORY_TEST") != "1" {
		t.Skip("set KITE_LIVE_MEMORY_TEST=1 to make a real model request")
	}

	// Match the application's .env behavior without overriding existing variables.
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

	client, err := gemini.FromEnv()
	if err != nil {
		t.Fatal(err)
	}

	conversation, err := os.ReadFile("testdata/conversation.txt")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	reply, err := core.RequestMemoryExtraction(ctx, client, string(conversation))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Raw model response:\n%s", reply.Message)
	if reply.Usage != nil {
		t.Logf("Token usage: %+v", *reply.Usage)
	}
	if reply.Truncated {
		t.Error("model response was truncated")
	}
}
