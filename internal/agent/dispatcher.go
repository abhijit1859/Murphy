package agent

import (
	"bufio"
	"encoding/json"
	"fmt"

	"github.com/abhijit1859/internal/tools"
	"github.com/abhijit1859/internal/types"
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

func (a *Agent) executeTool(
	scanner *bufio.Scanner,
	call ToolCall,
) (string, error) {

	if call.Name != "run_subagents" {
		return ExecuteTool(call)
	}

	if a.isSubagent {
		return "", fmt.Errorf(
			"subagents cannot delegate tasks",
		)
	}

	raw, err := json.Marshal(call.Args["tasks"])
	if err != nil {
		return "", err
	}

	var tasks []types.Task

	if err := json.Unmarshal(raw, &tasks); err != nil {
		return "", err
	}

	if len(tasks) == 0 || len(tasks) > 3 {
		return "", fmt.Errorf(
			"delegation requires 1 to 3 tasks",
		)
	}

	for _, task := range tasks {
		if task.Name == "" || task.Brief == "" {
			return "", fmt.Errorf("invalid task")
		}
	}

	results, err := a.RunSubagents(
		scanner,
		tasks,
		2,
	)
	if err != nil {
		return "", err
	}

	output := make([]map[string]any, 0, len(results))

	for _, result := range results {

		item := map[string]any{
			"name": result.Name,
		}

		if result.Err != nil {
			item["error"] = result.Err.Error()
		} else {
			item["output"] = result.Output
		}

		output = append(output, item)
	}

	data, err := json.Marshal(output)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
