package main

import (
	"log"
	"os"

	"github.com/abhijit1859/internal/agent"
)


func main(){
	apiKey:=os.Getenv("apikey")

	modelName:="gemini-3.1-flash-lite"

	model:=agent.NewGemini(apiKey,modelName)

	a:=agent.NewAgent(model)

	if err:=a.Run();err!=nil{
		log.Fatal(err)
	}
}
