package main

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
)

// Agent represents the LLM agent that can use tools to perform tasks.
// It maintains a conversation history and interacts with the OpenAI API.
type Agent struct {
	client   *openai.Client
	messages []openai.ChatCompletionMessageParamUnion
	model    string
}

// NewAgent creates a new agent with the given API client and model name.
// It initializes an empty conversation history.
func NewAgent(client *openai.Client, model string) *Agent {
	return &Agent{
		client:   client,
		messages: []openai.ChatCompletionMessageParamUnion{},
		model:    model,
	}
}

// AddUserMessage adds a user message to the conversation history.
// This is typically the initial prompt or follow-up user input.
func (a *Agent) AddUserMessage(content string) {
	a.messages = append(a.messages, openai.ChatCompletionMessageParamUnion{
		OfUser: &openai.ChatCompletionUserMessageParam{
			Content: openai.ChatCompletionUserMessageParamContentUnion{
				OfString: openai.String(content),
			},
		},
	})
}

// AddAssistantMessage adds an assistant message to the conversation history.
// This includes the assistant's response and any tool calls it made.
func (a *Agent) AddAssistantMessage(content string, toolCalls []openai.ChatCompletionMessageToolCallUnionParam) {
	a.messages = append(a.messages, openai.ChatCompletionMessageParamUnion{
		OfAssistant: &openai.ChatCompletionAssistantMessageParam{
			Content: openai.ChatCompletionAssistantMessageParamContentUnion{
				OfString: openai.String(content),
			},
			ToolCalls: toolCalls,
		},
	})
}

// AddToolMessage adds a tool execution result to the conversation history.
// This tells the LLM about the result of executing one of its tool calls.
func (a *Agent) AddToolMessage(toolCallID string, content string) {
	a.messages = append(a.messages, openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String(content),
			},
			ToolCallID: toolCallID,
		},
	})
}

// Run starts the agent loop that continues until the LLM provides a final response.
// It:
// 1. Sends the conversation history to the LLM
// 2. Processes the LLM's response
// 3. Executes any tool calls the LLM requests
// 4. Repeats until the LLM responds without requesting tools
// 5. Returns the final response from the LLM
func (a *Agent) Run(ctx context.Context) (string, error) {
	for {
		// Send conversation to LLM and get response
		resp, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    a.model,
			Messages: a.messages,
			Tools:    ToolDefinitions(),
		})

		if err != nil {
			return "", fmt.Errorf("error calling LLM: %w", err)
		}

		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("no choices in response from LLM")
		}

		// Get the assistant's response message
		assistantMessage := resp.Choices[0].Message

		// Reconstruct tool calls as parameters for sending back to the LLM
		toolCallParams := reconstructToolCallParams(assistantMessage.ToolCalls)

		// Add the assistant's response to the conversation history
		a.AddAssistantMessage(assistantMessage.Content, toolCallParams)

		// If the LLM didn't request any tools, we're done
		if len(assistantMessage.ToolCalls) == 0 {
			return assistantMessage.Content, nil
		}

		// Execute each requested tool and add the results to the conversation
		for _, toolCall := range assistantMessage.ToolCalls {
			result, err := ExecuteToolCall(toolCall)
			if err != nil {
				// If a tool execution fails, send the error to the LLM
				a.AddToolMessage(toolCall.ID, fmt.Sprintf("Error executing tool: %v", err))
				continue
			}

			// Add the successful tool result to the conversation
			a.AddToolMessage(result.ToolCallID, result.Content)
		}
	}
}

// reconstructToolCallParams converts the tool calls from the LLM's response
// into the parameter format needed to send back in subsequent requests.
func reconstructToolCallParams(toolCalls []openai.ChatCompletionMessageToolCallUnion) []openai.ChatCompletionMessageToolCallUnionParam {
	var params []openai.ChatCompletionMessageToolCallUnionParam

	for _, tc := range toolCalls {
		params = append(params, openai.ChatCompletionMessageToolCallUnionParam{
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

	return params
}
