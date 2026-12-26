package tools

import (
    "fmt"
    "io/fs"
    "os"
    "strings"
)

func SearchFiles(query string) (string, error) {
    root, err := os.OpenRoot(".")
    if err != nil {
        return "", err
    }
    defer root.Close()

    var results []string

    err = fs.WalkDir(root.FS(), ".", func(
        path string,
        d fs.DirEntry,
        err error,
    ) error {

        if err != nil {
            return err
        }

        if d.IsDir() {
            if d.Name() == ".git" || d.Name() == "node_modules" {
                return fs.SkipDir
            }

            return nil
        }

        if strings.Contains(
            strings.ToLower(d.Name()),
            strings.ToLower(query),
        ) {
            results = append(results, path)
        }

        if len(results) >= 100 {
            return fs.SkipAll
        }

        return nil
    })

    if err != nil {
        return "", err
    }

    if len(results) == 0 {
        return "No matching files found", nil
    }

    return strings.Join(results, "\n"), nil
}
func RegisterSearchFiles(r *Registry) {
    r.Register(Tool{
        Name:        "search_files",
        Description: "Recursively search project files by filename",

        Parameters: map[string]any{
            "type": "OBJECT",
            "properties": map[string]any{
                "query": map[string]any{
                    "type": "STRING",
                    "description": "Filename or partial filename",
                },
            },
            "required": []string{"query"},
        },

        Execute: func(args map[string]any) (string, error) {
            query, ok := args["query"].(string)

            if !ok || query == "" {
                return "", fmt.Errorf("invalid query")
            }

            return SearchFiles(query)
        },
    })
}