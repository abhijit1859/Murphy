package agentcontext

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/abhijit1859/internal/prompts"
	"github.com/abhijit1859/internal/types"
)

type Summarizer interface {
    Summarize(text string) (types.ModelResponse, error)
}

func Summarize(
    model Summarizer,
    messages []types.Message,
) (string, error) {

    if len(messages) == 0 {
        return "", nil
    }

    data, err := json.Marshal(messages)
    if err != nil {
        return "", err
    }

    prompt := prompts.SummaryPrompt +
        "\n\nConversation history:\n" +
        string(data)

    response, err := model.Summarize(prompt)
    if err != nil {
        return "", err
    }

    if strings.TrimSpace(response.Text) == "" {
        return "", fmt.Errorf("empty compaction summary")
    }

    return response.Text, nil
}