package guardrails

import "fmt"

type Budget struct {
	MaxSteps   int
	MaxTokens  int
	UsedSteps  int
	UsedTokens int
}

func NewBudget(maxSteps, maxTokens int) *Budget {
	return &Budget{
		MaxSteps:  maxSteps,
		MaxTokens: maxTokens,
	}
}

func (b *Budget) Record(tokens int) {
	b.UsedSteps++
	b.UsedTokens += tokens
}

func (b *Budget) Check() error {
	if b.UsedSteps >= b.MaxSteps {
		return fmt.Errorf("step budget exhausted")
	}

	if b.UsedTokens >= b.MaxTokens {
		return fmt.Errorf("token budget exhausted")
	}

	return nil
}
