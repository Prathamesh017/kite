# Implemented session flow

This section records the decisions in the current implementation. The earlier conversation notes below retain the design alternatives considered along the way.

## Decisions and reasoning

- Keep conversation history in memory for the current Kite process. The TUI keeps its own display history.
- Keep a rolling summary separately from the recent raw messages. Each new summary incorporates the previous summary and the older messages being removed.
- Trigger compaction at 70% of the model input limit using a local character-based token estimate. This is an approximation and can differ from provider usage.
- Keep the latest six messages, extending the retained group when needed to preserve a tool call and its results.
- Only replace the working summary and remove older messages after a successful, nonempty, non-truncated summary response. A failed summary follows the existing request error and retry handling.
- The main conversation is compacted. Task and read-back runs use their own context.
- The UI receives a Summarizing result before the summary request and a Continuing result afterward. It shows Thinking while the normal request runs.
- Summary requests contribute to cumulative tokens used. The context display retains the last normal input count until the next normal response reports usage.

## Trade-offs and limits

The threshold and six-message retention window are starting choices. A large recent tool result or a poor token estimate can still exceed the model limit. The implementation does not yet have a hard-limit fallback or automated compaction tests.

## Blog notes

A useful story for this version is how a growing conversation led to rolling summaries, why tool interactions must stay together, and why live UI progress requires yielding between agent steps. Record observed token counts and examples of retained or lost details when testing. Keep measurements separate from illustrative examples.

---

# Earlier session plan

Phase 2.1 — Session Management
Goal: Manage conversation context during one active Kite session. No conversation database or session restoration for now.
1. Session lifecycle
- Create a new session when Kite starts.
- Keep conversation history in memory.
- End the session when Kite closes.
- No need to persist the complete conversation.
2. Conversation history
Maintain:
- User messages
- Assistant responses
- Tool calls
- Tool results
Keep tool calls and their corresponding results together when managing history.
3. Conversation cropping
- Initially, keep the last 10 messages.
- Avoid removing parts of a tool interaction.
- Eventually move from message-count limits to token-based limits.
4. Conversation summarization
When history becomes too large:
- Summarize older messages.
- Preserve important decisions, task progress and constraints.
- Keep the summary alongside recent messages.
- Use both when constructing the next LLM request.
5. Context assembly
Centralize the process of deciding what to send to the LLM.

Initially include:
- System prompt
- Conversation summary (if available)
- Recent messages
- Relevant tool results
Don't blindly send everything.
6. Token budgeting
Account for:
- System prompt
- Conversation history
- Summary
- Tool definitions and results
- Space for the model's response
Implementation order
1. Session lifecycle
2. Conversation history
3. Conversation cropping
4. Conversation summarization
5. Context assembly
6. Token budgeting
Out of scope for now: Long-term memory, user preferences, project memory, persistent conversation storage and memory retrieval.

Important distinction:
- Session management = manages the current conversation.
- Memory management = retains useful information across conversations.
- Context assembly = decides what information goes into each LLM request.