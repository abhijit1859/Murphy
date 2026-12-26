package tools

import (
	"fmt"
	"sort"
	"strings"
)

// Tool describes a callable capability and its implementation.
// Execute is local to Murphy and is never serialized into model requests.
type Tool struct {
	Name        string                               `json:"name"`
	Description string                               `json:"description"`
	Parameters  map[string]any                       `json:"parameters"`
	Execute     func(map[string]any) (string, error) `json:"-"`
}

// Registry holds tools by their unique names.
// Register tools before sharing the registry with concurrent agents.
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	readFile := Tool{
		Name:        "read_file",
		Description: "Read a file from the project using a relative path",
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
		Execute: func(args map[string]any) (string, error) {
			path, ok := args["path"].(string)
			if !ok || path == "" {
				return "", fmt.Errorf("invalid path argument")
			}
			return ReadFile(path)
		},
	}

	return &Registry{
		tools: map[string]Tool{readFile.Name: readFile},
	}
}

func (r *Registry) Register(tool Tool) error {
	if strings.TrimSpace(tool.Name) == "" || tool.Execute == nil {
		return fmt.Errorf("tool requires a name and execution function")
	}
	if _, exists := r.tools[tool.Name]; exists {
		return fmt.Errorf("tool already registered: %s", tool.Name)
	}
	if r.tools == nil {
		r.tools = make(map[string]Tool)
	}
	r.tools[tool.Name] = tool
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) List() []Tool {
	result := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		result = append(result, tool)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

// Execute calls a registered tool. Callers must check permissions first.
func (r *Registry) Execute(name string, args map[string]any) (string, error) {
	tool, ok := r.Get(name)
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return tool.Execute(args)
}
