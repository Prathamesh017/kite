// Runs Kite's real TUI and memory flow with an isolated demo context limit.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"kite/internal/adapter/gemini"
	"kite/internal/adapter/sqlite"
	"kite/internal/adapter/tools"
	"kite/internal/adapter/tui"
	"kite/internal/core"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	root := os.Getenv("KITE_DEMO_DIR")
	if root == "" {
		return fmt.Errorf("set KITE_DEMO_DIR to a temporary directory")
	}
	loadEnv(".env")
	chat, err := gemini.FromEnv()
	if err != nil {
		return err
	}
	embedder, err := gemini.EmbeddingFromEnv()
	if err != nil {
		return err
	}
	home, project := root+"/home", root+"/japan-trip"
	for _, dir := range []string{home, project} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	if err := os.Setenv("HOME", home); err != nil {
		return err
	}
	if err := os.Chdir(project); err != nil {
		return err
	}
	dbs, err := sqlite.InitDatabases()
	if err != nil {
		return err
	}
	defer dbs.Close()
	agent := core.NewAgent(demoChat{Client: chat}, tools.Tools{}, embedder, dbs)
	tui.Init(agent)
	return nil
}

// demoChat changes only the context limit reported to the agent. Compaction,
// extraction, storage and retrieval all run through the normal Kite flow.
type demoChat struct {
	gemini.Client
}

func (c demoChat) Complete(ctx context.Context, prompt string, messages []core.Message, tools []core.ToolSpec, format *core.ReplyFormat) (core.Message, error) {
	reply, err := c.Client.Complete(ctx, prompt, messages, tools, format)
	if err == nil && format != nil && format.Name == "kite_reply" {
		reply.InputLimit = 1200
	}
	return reply, err
}

func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if ok && key != "" && os.Getenv(key) == "" {
			os.Setenv(key, strings.TrimSpace(value))
		}
	}
}
