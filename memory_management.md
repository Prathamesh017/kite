# Current memory design decisions

Memory management is being designed. Database initialization is in place. The unused file-memory helpers were removed. The older notes below include options that have not all been adopted.

## Scope and storage

- A user preference can apply across projects and general chats. Store user memories in a user-level SQLite database such as `~/.kite/memory.db`.
- Store project memories in each project's `.kite/memory.db`. A project session can retrieve both user and current-project memories. A general chat can retrieve user memories alone.
- Use the same memories table schema in both databases. Each file contains its own records.
- Start with SQLite for local use. PostgreSQL with pgvector is an alternative if shared storage or server-based vector search becomes useful. Cross-device synchronization is not provided by separate local files.

## Implemented database setup

Kite now initializes the user and project SQLite files with a shared `memories` table containing ID, scope, type, content, and timestamps. File-memory caching was removed from the code because the agent did not use it. Existing database files are left unchanged. Starting in the home directory opens only the user database.

Memory types live in `internal/core/memory.go`. SQLite initialization lives in `internal/adapter/sqlite` so the core can remain independent of the storage backend.

Memory extraction runs alongside summarization on the original older messages. The model returns structured candidates with scope, type, and content. Failed extraction does not block the summary and is not retried. Both requests contribute to session token usage.

Candidates are embedded and searched in their own scope. SQLite ranks vectors locally by cosine similarity, filtering by model and dimensions. The initial search uses a minimum score of 0.85 and returns at most two matches per candidate. Candidates without matches are inserted directly. Candidates with matches are sent together in one LLM review request. Validated add, update, delete and skip decisions are applied to SQLite. Changed content is embedded again before updating.

Retrieval runs once per user question. Up to two recent user preferences are included directly, and project memories fill the remaining places up to five total using cosine similarity with an initial threshold of 0.65. The selected memories accompany each main conversation request without entering raw history. User preferences currently have no general or situational classification. Retrieval failures are skipped. Integration tests use temporary databases.

## Memory shape

Scope describes where a memory applies. Type describes its content. Initial examples include user preferences and project facts, decisions, and conventions. Whether to introduce further subtypes remains open.

Omit a status field for the first version and update a current record in place when a fact changes. This sacrifices historical versions unless we add a separate history mechanism later.

## Processing direction

- Extract candidate memories from original older messages selected for compaction, before those messages disappear. Keep session summarization and long-term extraction separate.
- Find similar existing memories, then evaluate candidates and matches together in a model call. Go validates and applies the resulting decisions.
- Retrieve relevant memories for the current request from the applicable scopes.
- Embeddings require an embedding model operation for new or changed content and retrieval queries. The model and vector storage/search implementation remain undecided. A small SQLite collection can use cosine similarity in Go.

## Open decisions

Define what is worth persisting, the extraction failure policy, the initial schema and allowed types, and how retrieval selects relevant records. Decide whether historical decisions need their own storage before implementing reconciliation.

## Blog notes

For each increment, record the problem, alternatives, chosen design, trade-offs, and a small experiment. Useful examples include recalling a project decision after restarting Kite and showing how a user preference applies in two projects. Treat proposed behavior as planned until it is implemented and tested.

---

# Earlier memory design notes

I'd divide memory management into six responsibilities.
1. Memory extraction
   
   Identify useful information from conversations.
   
   Example: Extract that Kite uses SQLite.
2. Memory classification
   
   Determine what the information belongs to.
   
   Example: Project memory, user preference, technical decision.
3. Memory storage
   
   Persist extracted memories so they survive application restarts.
   
   Example: Save Kite's database choice in a database.
4. Memory retrieval
   
   Find relevant memories when a new request arrives.
   
   Example: Retrieve Kite's database choice when discussing migrations.
5. Memory reconciliation
   
   Handle new information that conflicts with existing memories.
   
   Example: PostgreSQL was previously selected, but now SQLite is selected.
6. Memory lifecycle
   
   Manage outdated, temporary, irrelevant and deleted memories.
   
   Example: Remove a temporary task instruction after it is no longer useful.

   ---

   ## Kite — Memory Extraction: When and Where

**Purpose:** Identify useful long-term memories from conversation history.

**When does it happen?**
- During conversation history compaction.
- When older messages are being processed and summarized.
- No need to run memory extraction after every individual message.

**Where does it happen?**
- Alongside conversation summarization.
- Both operations run independently and in parallel.

**Input:**
- The older batch of conversation messages that is about to be cropped.

**Two parallel operations:**

1. **Conversation summarization**
   - Summarize older messages.
   - Preserve relevant context for the current conversation.
   - Store the summary in the active session.

2. **Memory extraction**
   - Identify useful information worth retaining long-term.
   - Determine its scope (user, project, etc.).
   - Classify its memory type.
   - Produce candidate memory records for further processing.

**Important points:**
- Memory extraction is separate from conversation summarization.
- Failure of memory extraction should not block conversation summarization.
- Recent messages remain in the session and can be considered for extraction when they eventually become part of an older batch.
- Extracted memories are candidates; extraction does not automatically mean they should be saved.

**Current design decision:** Memory extraction is the first step of Kite's memory management pipeline.

---


## Kite — Memory Validation and Update Pipeline

**Goal:** Prevent duplicate memories, identify updates to existing information, and preserve relevant history.

### 1. Input
- Receive candidate memories from the memory extraction step.
- Example: 10 older conversation messages produce 5 candidate memories.

### 2. Similarity Search
For each candidate:
- Filter existing memories by applicable scope (user, project, etc.).
- Perform semantic/vector similarity search.
- Retrieve the closest matching memories.
- Use a configurable similarity threshold to filter weak matches.

Note: 70% similarity is an initial experimental threshold, not a universal rule.

### 3. LLM Evaluation
Send the new candidates and their matching existing memories to the LLM.

Ask the LLM to determine:
- Is the existing memory actually about the same subject?
- Is the new information genuinely new?
- Does it update or contradict an existing fact?
- Should the existing memory be preserved?

Possible actions:

- **ADD:** New information with no existing equivalent.
- **UPDATE:** Same fact, but its current value has changed.
- **KEEP:** Existing memory is already sufficient.
- **ADD RELATED:** Related information, but a separate fact.
- **DELETE:** Explicitly requested removal or confirmed obsolete record.

### 4. Preserve Memory History
Don't blindly overwrite important historical information.

Example:
- Previous decision: Kite uses PostgreSQL.
- New decision: Kite uses SQLite instead.

Maintain:
- Current semantic memory: Kite uses SQLite.
- Historical episodic memory: PostgreSQL was previously selected, followed by a switch to SQLite.

This allows the agent to understand both the current state and relevant decision history.

### 5. Apply Changes
- LLM returns structured decisions for each candidate.
- Go application validates the decisions.
- Application performs database inserts, updates, or deletions.
- Keep database operations separate from LLM evaluation.

### 6. Batch Processing
To reduce LLM calls:
1. Run similarity searches for all extracted candidates.
2. Collect their matching existing memories.
3. Send candidates and matches together in one LLM request.
4. Ask for a structured decision for each candidate.
5. Apply the returned decisions.

Split large batches when necessary.

### Final Pipeline

Memory Extraction → Similarity Search → LLM Evaluation → Application Validation → Database Updates

**Design principle:** Vector search finds potentially related memories. The LLM decides how the information relates. The application controls persistence.

**Initial implementation:** Start with this pipeline without introducing complex memory graphs or elaborate versioning. Preserve important historical decisions when updating current facts.
