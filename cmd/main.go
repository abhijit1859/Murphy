package main

import (
	"log"
	"os"

	"github.com/abhijit1859/internal/agent"
	"github.com/abhijit1859/internal/tools"
)

func main() {
	apiKey := os.Getenv("apikey")
	modelName := "gemini-3.1-flash-lite"

	registry := tools.NewRegistry()

	tools.RegisterReadFile(registry)
	tools.RegisterListDirectory(registry)
	tools.RegisterSearchFiles(registry)
	tools.RegisterWriteFile(registry)

	model := agent.NewGemini(
		apiKey,
		modelName,
		registry,
	)

	a := agent.NewAgent(model, registry)

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
