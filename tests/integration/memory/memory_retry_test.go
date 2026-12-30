package memory_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"kite/internal/adapter/gemini"
	"kite/internal/core"
)

func TestMemoryExtractionRetriesTransientResponses(t *testing.T) {
	t.Setenv("MAX_RETRIES", "2")
	t.Setenv("RETRY_INITIAL_DELAY", "1ms")
	t.Setenv("RETRY_MAX_DELAY", "2ms")
	t.Setenv("API_KEY", "test")
	t.Setenv("TEXT_MODEL_NAME", "test")

	for _, tc := range []struct {
		name        string
		status      int
		wantCalls   int32
		wantSuccess bool
	}{
		{"temporary failures", http.StatusServiceUnavailable, 3, true},
		{"permanent failure", http.StatusBadRequest, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if calls.Add(1) <= 2 {
					http.Error(w, "model unavailable", tc.status)
					return
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"memories\":[]}"}}]}`)
			}))
			defer server.Close()
			t.Setenv("API_URL", server.URL)
			client, err := gemini.FromEnv()
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			reply, err := core.RequestMemoryExtraction(ctx, client, "A sample conversation.")
			if (err == nil) != tc.wantSuccess || calls.Load() != tc.wantCalls {
				t.Fatalf("calls = %d, reply = %q, error = %v", calls.Load(), reply.Message, err)
			}
		})
	}
}
