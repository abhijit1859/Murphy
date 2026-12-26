package agent

import (
	"bufio"

	"fmt"

	"os"

	agentcontext "github.com/abhijit1859/internal/agentContext"
	"github.com/abhijit1859/internal/guardrails"
	"github.com/abhijit1859/internal/tools"
	"github.com/charmbracelet/glamour"
)

type Agent struct {
	model    Model
	messages []Message
	summary  string
	isSubagent bool
	registry   *tools.Registry
}

func NewAgent(model Model,registry *tools.Registry) *Agent {
	return &Agent{
		model:    model,
		messages: []Message{},
		registry: registry,
	}
}

func (a *Agent) Run() error {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("You > ")

		if !scanner.Scan() {
			return scanner.Err()
		}

		input := scanner.Text()

		if input == "exit" {
			return nil
		}

		if input == "" {
			continue
		}

		answer, err := a.RunTask(scanner,input)

		if err!=nil{
			return err
		}
		
		pretttyPrint(answer)
	}
}

func (a *Agent) execute(scanner *bufio.Scanner) (string,error) {
	budget := guardrails.NewBudget(5, 4096000000)

	for {

		if err := budget.Check(); err != nil {
			return "",err
		}

		if agentcontext.ShouldCompact(a.messages) {
			before := agentcontext.EstimateTokens(a.messages)

			compacted, err := agentcontext.Compact(a.model, a.messages)

			if err != nil {
				fmt.Println("Compaction failed", err)
			} else {
				after := agentcontext.EstimateTokens(compacted)

				if after < before {
					a.messages = compacted

					fmt.Printf("[Compaction]%d->%d tokens\n", before, after)
				}
			}
		}

		response, err := a.model.Generate(a.messages,!a.isSubagent)
		if err != nil {
			return "",err
		}

		budget.Record(response.Usage.TotalTokens)

		fmt.Printf(
			"[Usage] Steps: %d | Input: %d | Output: %d | Total spent: %d\n",
			budget.UsedSteps,
			response.Usage.InputTokens,
			response.Usage.OutputTokens,
			budget.UsedTokens,
		)

		a.messages = append(a.messages, Message{
			Role:       "assistant",
			Content:    response.Text,
			RawContent: response.RawContent,
		})

		if len(response.ToolCalls) == 0 {
			
			return response.Text,nil
		}

		results := make([]ToolResult, 0, len(response.ToolCalls))

		for _, call := range response.ToolCalls {

			payload := map[string]any{}

			if !guardrails.RequestPermision(scanner, call.Name, call.Args) {
				payload["error"] = "user denied tool execution"
			} else {
				fmt.Println("Executing tool:", call.Name)

				output, err := a.executeTool(scanner,call)

				if err != nil {
					payload["error"] = err.Error()
				} else {
					payload["output"] = output
				}

			}
			results = append(results, ToolResult{
				ID:       call.ID,
				Name:     call.Name,
				Response: payload,
			})

		}

		a.messages = append(a.messages, Message{
			Role:        "user",
			ToolResults: results,
		})
	}

}


func (a *Agent) RunTask(scanner *bufio.Scanner,task string) (string,error){
	a.messages=append(a.messages, Message{
		Role: "user",
		Content: task,
	})

	return  a.execute(scanner)
}

func pretttyPrint(response string){
	out,err:=glamour.Render(response,"dark")
	if err!=nil{
		fmt.Println(response)
		return 
	}
	fmt.Print(out)
}