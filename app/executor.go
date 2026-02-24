package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/openai/openai-go/v3"
)

// ToolCallResult represents the result of executing a tool call.
type ToolCallResult struct {
	ToolCallID string
	Content    string
}

// ExecuteToolCall executes a single tool call and returns the result.
// Supports Read, Write, and Bash tools.
func ExecuteToolCall(toolCall openai.ChatCompletionMessageToolCallUnion) (*ToolCallResult, error) {
	// Extract the function details from the union type
	name := toolCall.Function.Name
	arguments := toolCall.Function.Arguments
	id := toolCall.ID

	switch name {
	case "Read":
		return executeReadTool(id, arguments)
	case "Write":
		return executeWriteTool(id, arguments)
	case "Bash":
		return executeBashTool(id, arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// executeReadTool reads the contents of a file and returns the result.
// The tool expects a file_path parameter in its arguments.
func executeReadTool(id, arguments string) (*ToolCallResult, error) {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return nil, fmt.Errorf("error parsing arguments: %w", err)
	}

	filePath, ok := args["file_path"].(string)
	if !ok {
		return nil, fmt.Errorf("file_path argument not found or not a string")
	}

	// Read the file from the filesystem
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return &ToolCallResult{
		ToolCallID: id,
		Content:    string(content),
	}, nil
}

// executeWriteTool writes content to a file and returns the result.
// The tool expects file_path and content parameters in its arguments.
// If the file doesn't exist, it will be created. If it exists, it will be overwritten.
func executeWriteTool(id, arguments string) (*ToolCallResult, error) {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return nil, fmt.Errorf("error parsing arguments: %w", err)
	}

	filePath, ok := args["file_path"].(string)
	if !ok {
		return nil, fmt.Errorf("file_path argument not found or not a string")
	}

	content, ok := args["content"].(string)
	if !ok {
		return nil, fmt.Errorf("content argument not found or not a string")
	}

	// Write the content to the file with standard permissions (0644)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("error writing file: %w", err)
	}

	return &ToolCallResult{
		ToolCallID: id,
		Content:    "File written successfully",
	}, nil
}

// executeBashTool executes a shell command and returns the output.
// The tool expects a command parameter in its arguments.
// Both stdout and stderr are captured and returned as the result.
func executeBashTool(id, arguments string) (*ToolCallResult, error) {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return nil, fmt.Errorf("error parsing arguments: %w", err)
	}

	command, ok := args["command"].(string)
	if !ok {
		return nil, fmt.Errorf("command argument not found or not a string")
	}

	// Execute the shell command using sh -c
	cmd := exec.Command("sh", "-c", command)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	// Combine stdout and stderr for the result
	output := stdout.String() + stderr.String()
	if output == "" && err != nil {
		output = err.Error()
	}

	return &ToolCallResult{
		ToolCallID: id,
		Content:    output,
	}, nil
}
