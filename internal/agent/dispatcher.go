package agent

import (
	"fmt"

	"github.com/abhijit1859/internal/tools"
)
 

 

func ExecuteTool(call ToolCall) (string, error) {
	switch call.Name {

	case "read_file":
		path, ok := call.Args["path"].(string)

		if !ok || path == "" {
			return "", fmt.Errorf("invalid path argument")
		}

		return tools.ReadFile(path)

	default:
		return "", fmt.Errorf("unknown tool: %s", call.Name)
	}
}