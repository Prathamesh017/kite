package memory_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"kite/internal/adapter/gemini"
	"kite/internal/adapter/sqlite"
	"kite/internal/core"
)

type countingEmbedder struct {
	core.Embedder
	calls int
}

func (e *countingEmbedder) Embed(ctx context.Context, text string) (core.Embedding, error) {
	e.calls++
	return e.Embedder.Embed(ctx, text)
}

type retrievalLLM struct{ requests [][]core.Message }

func (l *retrievalLLM) Complete(_ context.Context, _ string, messages []core.Message, _ []core.ToolSpec, format *core.ReplyFormat) (core.Message, error) {
	if format == nil || format.Name != "kite_reply" {
		return core.Message{}, fmt.Errorf("unexpected model request")
	}
	l.requests = append(l.requests, append([]core.Message(nil), messages...))
	if len(l.requests) == 1 {
		return core.Message{ToolCalls: []core.ToolCall{{ID: "call-1", Name: "test"}}}, nil
	}
	return core.Message{Message: `{"answer":"OK","tasks":[]}`}, nil
}

func TestLiveMemoryRetrieval(t *testing.T) {
	if os.Getenv("KITE_LIVE_MEMORY_RETRIEVAL_TEST") != "1" {
		t.Skip("set KITE_LIVE_MEMORY_RETRIEVAL_TEST=1 to use Gemini embeddings")
	}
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
	embedder, err := gemini.EmbeddingFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	home, project := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(project)
	dbs, err := sqlite.InitDatabases()
	if err != nil {
		t.Fatal(err)
	}
	defer dbs.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	memories := []core.Memory{
		{Scope: core.MemoryScopeUser, Type: core.MemoryTypePreference, Content: "The user prefers concise answers."},
		{Scope: core.MemoryScopeProject, Type: core.MemoryTypeDecision, Content: "Kite stores project memories in SQLite."},
		{Scope: core.MemoryScopeProject, Type: core.MemoryTypeFact, Content: "The project mascot is a red fox."},
	}
	for i := range memories {
		memories[i].Embedding, err = embedder.Embed(ctx, memories[i].Content)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := dbs.HandleMemoryDistribution(ctx, memories); err != nil {
		t.Fatal(err)
	}

	counted, llm := &countingEmbedder{Embedder: embedder}, &retrievalLLM{}
	agent := core.NewAgent(llm, noTools{}, counted, dbs)
	result, err := agent.Ask(ctx, "How does Kite store project memories in SQLite?")
	if err != nil || result.Kind != core.AskedForTool {
		t.Fatalf("ask: %+v, %v", result, err)
	}
	for steps := 0; result.Kind != core.Answered; steps++ {
		if steps > 5 {
			t.Fatal("agent did not finish")
		}
		result, err = agent.Step(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
	if counted.calls != 1 || len(llm.requests) != 2 {
		t.Fatalf("query embeddings %d, chat requests %d", counted.calls, len(llm.requests))
	}
	for _, messages := range llm.requests {
		var count int
		for _, message := range messages {
			if !strings.HasPrefix(message.Message, "Relevant long-term memories") {
				continue
			}
			count++
			t.Logf("Retrieved context:\n%s", message.Message)
			if !strings.Contains(message.Message, "concise answers") ||
				!strings.Contains(message.Message, "Kite stores project memories in SQLite") ||
				strings.Contains(message.Message, "red fox") {
				t.Fatal("unexpected retrieved context")
			}
		}
		if count != 1 {
			t.Fatalf("expected one memory context, got %d", count)
		}
	}
}
