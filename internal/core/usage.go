package core

import (
	"context"
	"unicode/utf8"
)

// needsCompaction estimates the prepared input size using four characters per token.
// The estimate includes the prompt, messages and tool definitions.
func needsCompaction(limit int, prompt string, messages []Message, tools []ToolSpec, format *ReplyFormat) bool {
	if limit <= 0 {
		return false
	}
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
	estimatedTokens := (chars + 3) / 4
	return estimatedTokens*100 >= limit*70
}

// complete records each successful model response, including tool requests.
// Usage is kept out of conversation history because it is request metadata.
func (a *Agent) complete(ctx context.Context, prompt string, messages []Message, tools []ToolSpec, format *ReplyFormat) (Message, error) {
	a.usage.NeedsCompaction = needsCompaction(a.usage.InputLimit, prompt, messages, tools, format)
	// When NeedsCompaction is true, the next iteration will summarize older messages here.
	reply, err := a.llm.Complete(ctx, prompt, messages, tools, format)
	if err != nil {
		return reply, err
	}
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
	return reply, nil
}
