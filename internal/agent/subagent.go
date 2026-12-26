package agent

import (
	"bufio"
	"fmt"

	"github.com/abhijit1859/internal/types"
)

func (a *Agent) RunSubagent(
	scanner *bufio.Scanner,
	task types.Task,
) (string, error) {

	fmt.Printf("[Subagent: %s] Started\n", task.Name)

	child := NewAgent(a.model,a.registry)
	child.isSubagent=true

	result, err := child.RunTask(scanner, task.Brief)
	if err != nil {
		return "", err
	}

	fmt.Printf("[Subagent: %s] Completed\n", task.Name)

	return result, nil
}