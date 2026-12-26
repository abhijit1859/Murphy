package tools

import (
    "fmt"
    "io/fs"
    "os"
    "strings"
)

func ListDirectory(path string) (string, error) {
    root, err := os.OpenRoot(".")
    if err != nil {
        return "", err
    }
    defer root.Close()

    entries, err := fs.ReadDir(root.FS(), path)
    if err != nil {
        return "", err
    }

    var result strings.Builder

    for _, entry := range entries {
        if entry.IsDir() {
            fmt.Fprintf(&result, "[DIR]  %s\n", entry.Name())
        } else {
            fmt.Fprintf(&result, "[FILE] %s\n", entry.Name())
        }
    }

    return result.String(), nil
}

func RegisterListDirectory(r *Registry) {
    r.Register(Tool{
        Name:        "list_directory",
        Description: "List files and directories inside a project folder",

        Parameters: map[string]any{
            "type": "OBJECT",
            "properties": map[string]any{
                "path": map[string]any{
                    "type": "STRING",
                    "description": "Relative directory path. Use . for root",
                },
            },
            "required": []string{"path"},
        },

        Execute: func(args map[string]any) (string, error) {
            path, ok := args["path"].(string)

            if !ok || path == "" {
                return "", fmt.Errorf("invalid path")
            }

            return ListDirectory(path)
        },
    })
}