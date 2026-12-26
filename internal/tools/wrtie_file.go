package tools

import (
    "fmt"
    "os"
)

func WriteFile(
    path string,
    content string,
    overwrite bool,
) (string, error) {

    root, err := os.OpenRoot(".")
    if err != nil {
        return "", err
    }
    defer root.Close()

    flags := os.O_WRONLY | os.O_CREATE

    if overwrite {
        flags |= os.O_TRUNC
    } else {
        flags |= os.O_EXCL
    }

    file, err := root.OpenFile(path, flags, 0644)
    if err != nil {
        return "", err
    }

    _, err = file.WriteString(content)
    closeErr := file.Close()

    if err != nil {
        return "", err
    }

    if closeErr != nil {
        return "", closeErr
    }

    return fmt.Sprintf("Successfully wrote %s", path), nil
}

func RegisterWriteFile(r *Registry) {
    r.Register(Tool{
        Name:        "write_file",
        Description: "Create or replace a project file",

        Parameters: map[string]any{
            "type": "OBJECT",
            "properties": map[string]any{
                "path": map[string]any{
                    "type": "STRING",
                    "description": "Relative file path",
                },
                "content": map[string]any{
                    "type": "STRING",
                    "description": "Complete file contents",
                },
                "overwrite": map[string]any{
                    "type": "BOOLEAN",
                    "description": "Allow replacing an existing file",
                },
            },
            "required": []string{
                "path",
                "content",
                "overwrite",
            },
        },

        Execute: func(args map[string]any) (string, error) {
            path, pathOK := args["path"].(string)
            content, contentOK := args["content"].(string)
            overwrite, overwriteOK := args["overwrite"].(bool)

            if !pathOK || path == "" || !contentOK || !overwriteOK {
                return "", fmt.Errorf("invalid arguments")
            }

            return WriteFile(path, content, overwrite)
        },
    })
}