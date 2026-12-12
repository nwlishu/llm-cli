package main

import (
	"fmt"
	"llm-cli/internal/cli"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main(){
	godotenv.Load()
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
          log.Fatal("GROQ_API_KEY is not set")
      }
	  fmt.Println(apiKey)

	cli.Start(apiKey)
}