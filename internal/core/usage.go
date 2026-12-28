package core

import "unicode/utf8"

// needsCompaction checks the prepared input against the compaction threshold.
func needsCompaction(limit int, prompt string, messages []Message, tools []ToolSpec, format *ReplyFormat) bool {
	if limit <= 0 {
		return false
	}
	estimatedTokens := estimateInputTokens(prompt, messages, tools, format)
	return estimatedTokens*100 >= limit*70
}

// estimateInputTokens uses four characters per token as a rough estimate.
func estimateInputTokens(prompt string, messages []Message, tools []ToolSpec, format *ReplyFormat) int {
	chars := utf8.RuneCountInString(prompt)
	for _, m := range messages {
		chars += utf8.RuneCountInString(m.Role) + utf8.RuneCountInString(m.Message) + utf8.RuneCountInString(m.ToolCallID)
		for _, call := range m.ToolCalls {
			chars += utf8.RuneCountInString(call.ID) + utf8.RuneCountInString(call.Name) +
				utf8.RuneCountInString(call.Arguments) + utf8.RuneCount(call.ExtraContent)
		}
	}
	for _, tool := range tools {
		chars += utf8.RuneCountInString(tool.Name) + utf8.RuneCountInString(tool.Description) + utf8.RuneCount(tool.Parameters)
	}
	if format != nil {
		chars += utf8.RuneCountInString(format.Name) + utf8.RuneCount(format.Schema)
	}
	return (chars + 3) / 4
}

// recordUsage adds the response's token counts to the session totals.
// Request metadata is removed before the message enters conversation history.
func (a *Agent) recordUsage(reply *Message) {
	if reply.InputLimit > 0 {
		a.usage.InputLimit = reply.InputLimit
	}
	if reply.Usage == nil {
		a.usage.LastInput = 0
	} else {
		u := *reply.Usage
		a.usage.Input += u.Input
		a.usage.Output += u.Output
		if u.Total == 0 {
			u.Total = u.Input + u.Output
		}
		a.usage.Total += u.Total
		a.usage.LastInput = u.Input
	}
	reply.Usage = nil
	reply.InputLimit = 0
}
