package tools

import "fmt"


type Tool struct {
    Name        string
    Description string
    Parameters  map[string]any
    Execute     func(map[string]any) (string, error)
}

type Registry struct {
    tools map[string]Tool
}

func NewRegistry() *Registry {
    return &Registry{
        tools: make(map[string]Tool),
    }
}

func (r *Registry) Register(tool Tool) {
    r.tools[tool.Name] = tool
}

func (r *Registry) Get(name string) (Tool, bool) {
    tool, exists := r.tools[name]
    return tool, exists
}

func (r *Registry) List() []Tool {
    result := make([]Tool, 0, len(r.tools))

    for _, tool := range r.tools {
        result = append(result, tool)
    }

    return result
}


func RegisterReadFile(r *Registry) {
    r.Register(Tool{
        Name:        "read_file",
        Description: "Read a file from the project",

        Parameters: map[string]any{
            "type": "OBJECT",
            "properties": map[string]any{
                "path": map[string]any{
                    "type":        "STRING",
                    "description": "Relative file path",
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
    })
}