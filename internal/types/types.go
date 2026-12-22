package types

import "encoding/json"



type Message struct{
	Role string `json:"role"`
	Content string `json:"content"`
	RawContent json.RawMessage
	ToolResults []ToolResult
	IsSummary bool `json:"is_summary,omitempty"`
}

type ToolCall struct{
	ID string
	Name string
	Args map[string]any
}

type ToolResult struct{
	ID string
	Name string
	Response map[string]any
}

type Model interface {
	Generate(messages []Message,allowDelegation bool) (ModelResponse, error)
	Summarize(mesages string) (ModelResponse,error)
}

type ModelResponse struct {
	Text       string
	ToolCalls  []ToolCall
	RawContent json.RawMessage
	Usage Usage
}

type Usage struct{
	InputTokens int
	OutputTokens int
	ThoughtTokens int
	CachedTokens int
	TotalTokens int
}



type Task struct{
	Name string
	Brief string
}

type TaskResult struct{
	Name string
	Output string
	Err error
}