package agent

import (
	"bufio"
	"fmt"
	"sync"

	"github.com/abhijit1859/internal/types"
	 
)

func (a *Agent) RunSubagents(scanner *bufio.Scanner, tasks []types.Task, maxWorkers int) ([]types.TaskResult, error) {

	if maxWorkers <= 0 {
		return nil, fmt.Errorf("invalid worker count")
	}
	jobs := make(chan int)
	results := make([]types.TaskResult, len(tasks))
	var wg sync.WaitGroup
	workers := min(maxWorkers, len(tasks))
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index:=range jobs{
				task:=tasks[index]

				output,err:=a.RunSubagent(scanner,task)

				results[index]=types.TaskResult{
					Name: task.Name,
					Output: output,
					Err: err,
				}
			}
		}()
	}
	for i := range tasks {
		jobs <- i
	}

	close(jobs)

	wg.Wait()

	return results, nil
}
