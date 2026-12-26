package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/abhijit1859/internal/tools"
)

type Gemini struct {
	apiKey string
	model  string
	client *http.Client
	registry *tools.Registry
}

type geminiUsage struct {
	PromptTokenCount        int `json:"promptTokenCount"`
	CandidatesTokenCount    int `json:"candidatesTokenCount"`
	ThoughtsTokenCount      int `json:"thoughtsTokenCount"`
	CachedContentTokenCount int `json:"cachedContentTokenCount"`
	TotalTokenCount         int `json:"totalTokenCount"`
}

var readFileTool = geminiFunction{
	Name:        "read_file",
	Description: "Read cmd/main.go from the project",
	Parameters: map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "STRING",
				"description": "Relative path to the file",
			},
		},
		"required": []string{"path"},
	},
}

var runSubagentsTool = geminiFunction{
	Name: "run_subagents",

	Description: "Delegate independent tasks to fresh subagents and collect their results",

	Parameters: map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"tasks": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"name": map[string]any{
							"type": "STRING",
						},
						"brief": map[string]any{
							"type": "STRING",
						},
					},
					"required": []string{
						"name",
						"brief",
					},
				},
			},
		},
		"required": []string{"tasks"},
	},
}

func NewGemini(apiKey string, model string,registry *tools.Registry) *Gemini {
	return &Gemini{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
		registry: registry,
	}
}

func (g *Gemini) generate(messages []Message, enableTools bool, allowDelegation bool) (ModelResponse, error) {
	contents := make([]json.RawMessage, 0, len(messages))

	for _, msg := range messages {

		if len(msg.RawContent) > 0 {
			contents = append(contents, msg.RawContent)
			continue
		}

		role := msg.Role

		if role == "assistant" {
			role = "model"
		}

		content := geminiContent{
			Role: role,
		}

		if len(msg.ToolResults) > 0 {
			content.Role = "user"

			for _, result := range msg.ToolResults {
				content.Parts = append(content.Parts, geminiPart{
					FunctionResponse: &geminiFunctionResponse{
						ID:       result.ID,
						Name:     result.Name,
						Response: result.Response,
					},
				})
			}
		} else {
			content.Parts = []geminiPart{
				{Text: msg.Content},
			}
		}

		raw, err := json.Marshal(content)
		if err != nil {
			return ModelResponse{}, err
		}

		contents = append(contents, raw)
	}

	request := geminiRequest{
		Contents: contents,
	}

	if enableTools {

		functions:=make([]geminiFunction,0)

		for _,tool:=range g.registry.List(){
			functions=append(functions,geminiFunction{
				Name: tool.Name,
				Description: tool.Description,
				Parameters: tool.Parameters,
			})
		}
		if allowDelegation {
			functions = append(
				functions,
				runSubagentsTool,
			)
		}

		request.Tools = []geminiTool{
			{
				FunctionDeclarations: functions,
			},
		}
	}

	body, err := json.Marshal(request)
	if err != nil {
		return ModelResponse{}, err
	}

	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent",
		g.model,
	)

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return ModelResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return ModelResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ModelResponse{}, fmt.Errorf(
			"Gemini API error: %s",
			resp.Status,
		)
	}

	var result geminiResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ModelResponse{}, err
	}

	if len(result.Candidates) == 0 {
		return ModelResponse{}, fmt.Errorf("no candidates returned")
	}

	rawContent := result.Candidates[0].Content

	var content geminiContent

	if err := json.Unmarshal(rawContent, &content); err != nil {
		return ModelResponse{}, err
	}

	response := ModelResponse{
		RawContent: rawContent,
		Usage: Usage{
			InputTokens:   result.UsageMetadata.PromptTokenCount,
			OutputTokens:  result.UsageMetadata.CandidatesTokenCount,
			ThoughtTokens: result.UsageMetadata.ThoughtsTokenCount,
			CachedTokens:  result.UsageMetadata.CachedContentTokenCount,
			TotalTokens:   result.UsageMetadata.TotalTokenCount,
		},
	}

	var answer strings.Builder

	for _, part := range content.Parts {

		if part.FunctionCall != nil {
			response.ToolCalls = append(response.ToolCalls, ToolCall{
				ID:   part.FunctionCall.ID,
				Name: part.FunctionCall.Name,
				Args: part.FunctionCall.Args,
			})
		}

		if !part.Thought {
			answer.WriteString(part.Text)
		}
	}

	response.Text = answer.String()

	if response.Text == "" && len(response.ToolCalls) == 0 {
		return ModelResponse{}, fmt.Errorf("empty model response")
	}

	return response, nil
}

func (g *Gemini) Generate(messages []Message,allowDelegation bool) (ModelResponse, error) {
	return g.generate(messages, true,allowDelegation)
}

func (g *Gemini) Summarize(text string) (ModelResponse, error) {
	return g.generate([]Message{
		{
			Role:    "user",
			Content: text,
		},
	}, false,false)
}
