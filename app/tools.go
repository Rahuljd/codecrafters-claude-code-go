package main

import (
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

// ToolDefinitions returns the list of available tools for the LLM.
// Each tool represents a capability the model can use (Read, Write, Bash).
func ToolDefinitions() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{
		readToolDefinition(),
		writeToolDefinition(),
		bashToolDefinition(),
	}
}

// readToolDefinition defines the Read tool which allows reading file contents.
// Parameters:
//   - file_path (required): The path to the file to read
func readToolDefinition() openai.ChatCompletionToolUnionParam {
	return openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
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
	})
}

// writeToolDefinition defines the Write tool which allows writing content to files.
// Parameters:
//   - file_path (required): The path of the file to write to
//   - content (required): The content to write to the file
func writeToolDefinition() openai.ChatCompletionToolUnionParam {
	return openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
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
	})
}

// bashToolDefinition defines the Bash tool which allows executing shell commands.
// Parameters:
//   - command (required): The command to execute
func bashToolDefinition() openai.ChatCompletionToolUnionParam {
	return openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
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
	})
}
