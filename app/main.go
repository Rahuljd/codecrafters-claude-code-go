package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	// Initialize conversation with the user's prompt
	messages := []openai.ChatCompletionMessageParamUnion{
		{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(prompt),
				},
			},
		},
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	// Agent loop: continue until the model responds without tool calls
	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    "anthropic/claude-haiku-4.5",
				Messages: messages,
				Tools: []openai.ChatCompletionToolUnionParam{
					openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
						Name: "Read",
						Parameters: shared.FunctionParameters{
							"type": "object",
							"properties": map[string]interface{}{
								"file_path": map[string]interface{}{
									"type":        "string",
									"description": "The path to the file to read",
								},
							},
							"required": []string{"file_path"},
						},
					}),
					openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
						Name: "Write",
						Parameters: shared.FunctionParameters{
							"type": "object",
							"properties": map[string]interface{}{
								"file_path": map[string]interface{}{
									"type":        "string",
									"description": "The path of the file to write to",
								},
								"content": map[string]interface{}{
									"type":        "string",
									"description": "The content to write to the file",
								},
							},
							"required": []string{"file_path", "content"},
						},
					}),
					openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
						Name: "Bash",
						Parameters: shared.FunctionParameters{
							"type": "object",
							"properties": map[string]interface{}{
								"command": map[string]interface{}{
									"type":        "string",
									"description": "The command to execute",
								},
							},
							"required": []string{"command"},
						},
					}),
				},
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		// Get the assistant's response message
		assistantMessage := resp.Choices[0].Message

		// Reconstruct tool calls as parameters
		var toolCallParams []openai.ChatCompletionMessageToolCallUnionParam
		for _, tc := range assistantMessage.ToolCalls {
			toolCallParams = append(toolCallParams, openai.ChatCompletionMessageToolCallUnionParam{
				OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
					ID:   tc.ID,
					Type: "function",
					Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				},
			})
		}

		// Add the assistant's response to the conversation
		messages = append(messages, openai.ChatCompletionMessageParamUnion{
			OfAssistant: &openai.ChatCompletionAssistantMessageParam{
				Content:   openai.ChatCompletionAssistantMessageParamContentUnion{OfString: openai.String(assistantMessage.Content)},
				ToolCalls: toolCallParams,
			},
		})

		// Check if there are tool calls to execute
		if len(assistantMessage.ToolCalls) == 0 {
			// No tool calls, we're done - print the final message
			fmt.Print(assistantMessage.Content)
			break
		}

		// Execute each tool call
		for _, toolCall := range assistantMessage.ToolCalls {
			if toolCall.Function.Name == "Read" {
				// Parse the arguments to get the file path
				var args map[string]interface{}
				err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error parsing arguments: %v\n", err)
					os.Exit(1)
				}

				filePath, ok := args["file_path"].(string)
				if !ok {
					fmt.Fprintf(os.Stderr, "file_path argument not found or not a string\n")
					os.Exit(1)
				}

				// Read the file
				content, err := os.ReadFile(filePath)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
					os.Exit(1)
				}

				// Add the tool result to the conversation
				messages = append(messages, openai.ChatCompletionMessageParamUnion{
					OfTool: &openai.ChatCompletionToolMessageParam{
						Content:    openai.ChatCompletionToolMessageParamContentUnion{OfString: openai.String(string(content))},
						ToolCallID: toolCall.ID,
					},
				})
			} else if toolCall.Function.Name == "Write" {
				// Parse the arguments to get file path and content
				var args map[string]interface{}
				err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error parsing arguments: %v\n", err)
					os.Exit(1)
				}

				filePath, ok := args["file_path"].(string)
				if !ok {
					fmt.Fprintf(os.Stderr, "file_path argument not found or not a string\n")
					os.Exit(1)
				}

				content, ok := args["content"].(string)
				if !ok {
					fmt.Fprintf(os.Stderr, "content argument not found or not a string\n")
					os.Exit(1)
				}

				// Write the file
				err = os.WriteFile(filePath, []byte(content), 0644)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error writing file: %v\n", err)
					os.Exit(1)
				}

				// Add the tool result to the conversation
				messages = append(messages, openai.ChatCompletionMessageParamUnion{
					OfTool: &openai.ChatCompletionToolMessageParam{
						Content:    openai.ChatCompletionToolMessageParamContentUnion{OfString: openai.String("File written successfully")},
						ToolCallID: toolCall.ID,
					},
				})
			} else if toolCall.Function.Name == "Bash" {
				// Parse the arguments to get the command
				var args map[string]interface{}
				err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error parsing arguments: %v\n", err)
					os.Exit(1)
				}

				command, ok := args["command"].(string)
				if !ok {
					fmt.Fprintf(os.Stderr, "command argument not found or not a string\n")
					os.Exit(1)
				}

				// Execute the command
				cmd := exec.Command("sh", "-c", command)
				var stdout bytes.Buffer
				var stderr bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr

				err = cmd.Run()

				// Combine stdout and stderr for the result
				output := stdout.String() + stderr.String()
				if output == "" && err != nil {
					output = err.Error()
				}

				// Add the tool result to the conversation
				messages = append(messages, openai.ChatCompletionMessageParamUnion{
					OfTool: &openai.ChatCompletionToolMessageParam{
						Content:    openai.ChatCompletionToolMessageParamContentUnion{OfString: openai.String(output)},
						ToolCallID: toolCall.ID,
					},
				})
			}
		}
	}
}
