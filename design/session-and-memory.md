# Kite: Session and Memory Management

Decisions 24 onward: how Kite manages the current conversation and remembers useful information across sessions. Back to the [architecture overview](../ARCHITECTURE.md). Previous: [the run loop, limits and tasks](run-loop-and-tasks.md).

### Decision 24: Session history and UI history have separate owners

**Context:** The model needs conversation history to answer follow-up questions. The UI also needs lines to display, including progress messages.

**Decision:** The core owns the messages sent to the model. The TUI keeps its own display history. Starting Kite creates a new in-memory conversation.

**Why:** The core can shorten its model context without removing lines the user is reading. A different UI can use the same agent contract.

### Decision 25: Track reported usage and estimate the next input

**Context:** A conversation grows with user messages, model replies and tool interactions. The model reports usage after a request, but Kite needs to decide whether to compact before sending the next one.

**Decision:** The core adds reported input and output usage to the session total and keeps the latest input count. The Gemini adapter looks up the model's input limit when supported. Activity shows `Tokens Used` and `Context`.

Before a main conversation request, Kite estimates the prepared input using character counts for the prompt, messages, tools and reply schema. It uses roughly four characters per token.

**Why:** This avoids an extra token-counting API call for every step. It is an estimate, and compaction is skipped if the input limit is unknown.

### Decision 26: Compact at 70% and retain recent messages

**Context:** Sending the entire conversation forever eventually exceeds the input window. Keeping only a fixed number of messages can discard useful information even when space is available.

**Decision:** At an estimated 70% of the input limit, summarize older messages while retaining the latest six. Adjust the cut to avoid separating tool results from their calls. Keep the summary separately and merge it into the next summary.

Only replace the summary and remove older messages after receiving a complete, nonempty summary. Task and read-back runs use their own context.

**Why:** Recent messages preserve the immediate exchange while the summary carries earlier decisions. The threshold leaves room for growth, although a large recent message can still exceed the limit.

### Decision 27: Yield before summarization

**Context:** A synchronous model request can take time. The UI needs a chance to show progress before it starts.

**Decision:** The core returns a `Summarizing` step first. The next step performs the summary and memory work, then returns `Continuing` before the normal request resumes.

**Why:** This follows the existing step-by-step agent loop. The UI chooses how to display the status.

### Decision 28: Separate long-term memory from the session summary

**Context:** A summary helps the current conversation, but closing Kite discards it. Some decisions and preferences remain useful in a later session.

**Decision:** Extract durable memory candidates from the original older messages at the same time as summarization. Use separate model requests for the summary and extraction. The extraction prompt asks for concise, self-contained facts and excludes guesses, secrets and temporary tasks.

**Why:** A summary is written for the current conversation. Individual memories can be retrieved and updated independently. Extraction failures do not stop a successful summary. Short sessions that never compact may produce no memories.

### Decision 29: Use user and project scopes

**Context:** A personal preference can apply in many projects, while a project decision should remain with its project.

**Decision:** Store user preferences in `~/.kite/memory.db` and project facts, decisions and conventions in `<working-directory>/.kite/memory.db`. Both databases use the same table shape. Starting in the home directory opens only the user database.

**Why:** Scope determines where a memory applies. Local SQLite keeps the initial implementation simple. These files do not synchronize across devices.

### Decision 30: Keep storage behind a port

**Context:** The core needs to save and search memories without depending on a particular database.

**Decision:** Define memory types and the `MemoryStore` contract in the core. The SQLite adapter creates the tables and implements storage and search. The core also uses an `Embedder` port, implemented by the Gemini adapter.

**Why:** The core owns memory behavior, while adapters own database operations and provider communication. A different backend can implement the same contracts.

### Decision 31: Embed and compare candidates within their scope

**Context:** Repeated conversations can produce overlapping memories. Text equality misses differently worded versions of the same fact.

**Decision:** Embed each candidate and store its vector and model name with the memory. Search the candidate's scope for up to two matches at cosine similarity 0.85 or higher. SQLite stores vectors as JSON and the adapter ranks them in Go, comparing only compatible models and dimensions.

**Why:** This is sufficient for a small local collection. Similarity finds possible overlap, but it cannot determine whether a fact has changed.

### Decision 32: Review matching candidates together

**Context:** A similar candidate may be a duplicate, an update or a separate fact. A similarity score alone cannot choose the action.

**Decision:** Insert candidates with no matches directly. Send candidates with matches to the model in one review request. Validate and apply add, update, delete or skip decisions. Embed changed content again before updating its stored vector.

**Why:** Batching reduces review calls. The model proposes decisions and the core validates them before the store is changed. Records are updated in place, so previous versions are not retained.

### Decision 33: Retrieve memories for each question

**Context:** A fresh session needs useful context without sending every stored memory.

**Decision:** Load up to two recent user preferences directly. Fill the remaining slots, up to five total, with project matches at cosine similarity 0.65 or higher. Embed the question once for project search. Include selected memories as reference context without adding them to raw conversation history.

**Why:** This keeps retrieval bounded and allows project context to vary with the question. User preferences currently have no distinction between general and situational preferences.

### Decision 34: Retry transient memory API failures

**Context:** Embedding, extraction and review calls can encounter temporary provider failures.

**Decision:** Use the same capped exponential backoff with random jitter as other model requests. Respect cancellation and the configured retry count. Memory failures are best effort and do not interrupt the normal conversation.

**Why:** Temporary errors can recover without manual intervention. A failed memory operation may still mean information is not saved or retrieved; there is no durable retry queue.

## Testing and limitations

The opt-in integration checks cover embedding, extraction, review and retrieval. Some checks use scripted chat replies while calling the live embedding API; live model checks require Gemini credentials. The [two-session demo](../assets/demo-v2.tape) uses reduced demo-only compaction settings to show persistence quickly.

The thresholds are starting values. Evaluate recall and false matches with real conversations before tuning them. Full transcript restoration, cross-device synchronization and a hard context-limit fallback remain outside this design.
