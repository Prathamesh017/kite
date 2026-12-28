package core

import "context"

// complete records each successful model response, including tool requests.
// Usage is kept out of conversation history because it is request metadata.
func (a *Agent) complete(ctx context.Context, prompt string, messages []Message, tools []ToolSpec, format *ReplyFormat) (Message, error) {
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
