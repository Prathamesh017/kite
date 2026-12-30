# Changelog

All notable changes to Kite are listed here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/). Each finished phase is a minor version while Kite is below 1.0.

## [Unreleased]

## [0.2.0]

Session and memory management.

### Added

- Show cumulative reported tokens and the latest input context against the model input limit in Activity.
- Compact older conversation messages into a rolling summary at an estimated 70% of the known input limit, retaining recent messages and complete tool interactions.
- Extract durable memories alongside summarization. Store user preferences and project facts, decisions and conventions in separate local SQLite databases.
- Generate Gemini embeddings for memories and queries. Search by cosine similarity within the matching scope and embedding model.
- Review similar memories in a batch with the model and apply add, update, delete or skip decisions.
- Retrieve recent user preferences and relevant project memories for each question.
- Show summarization progress in the terminal and retry transient embedding and memory API requests with exponential backoff and jitter.
- Add opt-in integration checks and a short demo showing memory across two Kite sessions.

### Notes

- Full chat history remains in memory for the active process. Only extracted memories persist across restarts.
- Extraction runs during compaction, so short sessions may end before any memories are saved. Memory failures do not interrupt the chat.
- The demo uses smaller compaction settings to make the flow visible in a short recording.

## [0.1.1] - 2026-11-10

A refactor: Kite is rebuilt on hexagonal architecture (ports and adapters). It does the same things as 0.1.0, except for the changes below.

### Changed

- The agent moved out of the terminal UI into a core that knows no UI, no model provider and no filesystem. The UI, the model client and the file tools plug into it through three ports. The README has a diagram.
- The agent works step by step. One call starts a question, and the UI keeps asking for the next step until the answer. Tool progress, task progress and retries reach the screen this way.
- The model's reply format is simpler: an answer, or a list of tasks. A `read_back` check replies with a yes or no instead of PASS or FAIL.
- When all tasks pass, the answer is the list of tasks with each reply indented under its task ("2 of 2 tasks passed"). It is no longer a one-line summary written by the model, and the "summarizing" status is gone.

### Fixed

- Tool calls no longer fail with a 400 error on Gemini 3 models ("missing a thought_signature").
- A rejected model request now shows the provider's own message, not only the status code.

### Removed

- The code of the earlier version, with its tests. Tests for the new core are still to be written.

## [0.1.0] - 2026-10-14

Phase 1: from LLM to coding agent.

### Added

- Terminal UI with Bubble Tea: header, activity, tasks, terminal, and chat panels, with themes (ctrl+t) and mouse scrolling.
- Model client for any OpenAI-compatible chat endpoint, set in `.env` (`API_KEY`, `TEXT_MODEL_NAME`, `API_URL`).
- Agent loop: the model can call tools, get the results back, and continue until it answers.
- Tools: `list_files`, `read_file`, and `write_file`.
- Stop rules: a maximum number of iterations (`MAX_ITERATIONS`) and tool calls (`MAX_TOOL_CALLS`). A reply cut off by the length limit is marked.
- Retries with backoff for failed model requests (`MAX_RETRIES`, `RETRY_INITIAL_DELAY`, `RETRY_MAX_DELAY`).
- A timeout per request (`REQUEST_TIMEOUT`, default 60s) and per run (1 minute). On a run timeout, the question goes back into the input.
- Cancel with Esc. ctrl+c still quits.
- Task mode: the model splits a request into tasks, each run on its own with the results of the earlier ones. A short summary is shown when all tasks pass.
- Verification policies for tasks: `none`, `tool_result`, and `read_back`. A `read_back` task is checked in a fresh request that reads the files back and replies PASS or FAIL.
- Tasks list the files they will create, and no task runs if any of those files already exists.
- Tests for cancel, timeout, tool runs, task checks, and blocked files (`task test`).
- Debugging with Delve (`task debug`).

### Security

- `read_file` refuses `.env`, `.env.*`, `*.pem`, and anything under `.git/`, including through symlinks.
- `write_file` only creates new files inside the workspace and never overwrites.

[Unreleased]: https://github.com/Prathamesh017/KITE/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/Prathamesh017/KITE/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/Prathamesh017/KITE/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Prathamesh017/KITE/releases/tag/v0.1.0
