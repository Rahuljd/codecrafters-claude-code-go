package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// main is the entry point of the Claude Code agent program.
// It:
// 1. Parses command-line flags to get the user's prompt
// 2. Initializes the LLM client with API credentials
// 3. Creates an agent and starts the agent loop
// 4. Prints the final response from the LLM
func main() {
	// Parse command-line arguments
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	// Get API credentials from environment variables
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	// Initialize the LLM client
	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	// Print debug header for logging
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	// Create and run the agent
	agent := NewAgent(&client, "anthropic/claude-haiku-4.5")
	agent.AddUserMessage(prompt)

	// Execute the agent loop until we get a final response
	result, err := agent.Run(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Print the final response
	fmt.Print(result)
}
