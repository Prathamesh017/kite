package memory_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kite/internal/adapter/gemini"
	"kite/internal/adapter/sqlite"
	"kite/internal/core"
)

const (
	oldDatabase = "Kite stores project memories in PostgreSQL with one database per project."
	newDatabase = "Kite stores project memories in SQLite with one database per project."
	oldCache    = "Kite uses the legacy shared memory cache for storing temporary user preferences."
	newCache    = "Kite no longer uses the legacy shared memory cache for storing temporary user preferences; it was removed without replacement."
)

// scriptedConversation keeps chat and extraction deterministic while using Gemini for review.
type scriptedConversation struct {
	gemini  gemini.Client
	reviews []string
}

func (s *scriptedConversation) Complete(ctx context.Context, prompt string, messages []core.Message, tools []core.ToolSpec, format *core.ReplyFormat) (core.Message, error) {
	if format == nil {
		return core.Message{Message: "Earlier conversation summarized."}, nil
	}
	switch format.Name {
	case "kite_reply":
		return core.Message{Message: `{"answer":"OK","tasks":[]}`, InputLimit: 1}, nil
	case "kite_memories":
		data, err := json.Marshal(map[string]any{"memories": []map[string]string{
			{"scope": "project", "type": "decision", "content": newDatabase},
			{"scope": "project", "type": "convention", "content": newCache},
		}})
		return core.Message{Message: string(data)}, err
	case "kite_memory_review":
		reply, err := s.gemini.Complete(ctx, prompt, messages, tools, format)
		if err == nil {
			s.reviews = append(s.reviews, reply.Message)
		}
		return reply, err
	default:
		return core.Message{}, fmt.Errorf("unexpected format %q", format.Name)
	}
}

type noTools struct{}

type recordingMemoryStore struct {
	*sqlite.Databases
	matches [][]core.MemoryMatch
}

func (s *recordingMemoryStore) FindSimilarMemories(ctx context.Context, scope core.MemoryScope, query core.Embedding, limit int, min float64) ([]core.MemoryMatch, error) {
	matches, err := s.Databases.FindSimilarMemories(ctx, scope, query, limit, min)
	s.matches = append(s.matches, matches)
	return matches, err
}

func (noTools) Specs() []core.ToolSpec                     { return nil }
func (noTools) Run(context.Context, string, string) string { return "" }

func TestLiveMemoryReview(t *testing.T) {
	if os.Getenv("KITE_LIVE_MEMORY_REVIEW_TEST") != "1" {
		t.Skip("set KITE_LIVE_MEMORY_REVIEW_TEST=1 to use Gemini embeddings and review")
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
	chat, err := gemini.FromEnv()
	if err != nil {
		t.Fatal(err)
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
	if dbs.Project == nil {
		t.Fatalf("missing project database in %s", filepath.Base(project))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, seed := range []struct {
		content string
		kind    core.MemoryType
	}{
		{oldDatabase, core.MemoryTypeDecision}, {oldCache, core.MemoryTypeConvention},
	} {
		vector, err := embedder.Embed(ctx, seed.content)
		if err != nil {
			t.Fatal(err)
		}
		if err := dbs.HandleMemoryDistribution(ctx, []core.Memory{{
			Scope: core.MemoryScopeProject, Type: seed.kind, Content: seed.content, Embedding: vector,
		}}); err != nil {
			t.Fatal(err)
		}
	}

	llm := &scriptedConversation{gemini: chat}
	store := &recordingMemoryStore{Databases: dbs}
	agent := core.NewAgent(llm, noTools{}, embedder, store)
	for i := 0; i < 4; i++ {
		result, err := agent.Ask(ctx, "Test memory compaction.")
		if err != nil {
			t.Fatal(err)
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
	}
	if len(llm.reviews) != 1 {
		t.Fatalf("expected one batch review, got %d", len(llm.reviews))
	}
	if len(store.matches) != 2 || len(store.matches[0]) == 0 || len(store.matches[1]) == 0 {
		t.Fatalf("expected matches for both candidates, got %d search results", len(store.matches))
	}
	for i, matches := range store.matches {
		for _, match := range matches {
			t.Logf("Candidate %d matched memory %d with cosine similarity %.4f", i, match.Memory.ID, match.Similarity)
		}
	}
	t.Logf("Gemini review: %s", llm.reviews[0])
	var review struct {
		Decisions []struct {
			Index  int    `json:"candidate_index"`
			Action string `json:"action"`
		} `json:"decisions"`
	}
	if err := json.Unmarshal([]byte(llm.reviews[0]), &review); err != nil {
		t.Fatal(err)
	}
	actions := map[int]string{}
	for _, decision := range review.Decisions {
		actions[decision.Index] = decision.Action
	}
	if actions[0] != "update" || actions[1] != "delete" {
		t.Fatalf("expected update and delete, got %v", actions)
	}
	rows, err := dbs.Project.Query("SELECT content FROM memories ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var contents []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			t.Fatal(err)
		}
		contents = append(contents, content)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("Stored memories after review: %v", contents)
	if len(contents) != 1 || !strings.Contains(strings.ToLower(contents[0]), "sqlite") || strings.Contains(contents[0], "legacy shared memory cache") {
		t.Fatalf("unexpected stored memories: %v", contents)
	}
}
