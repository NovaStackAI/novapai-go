// NovaPAI Go SDK Example
// Install: go get github.com/sashabaranov/go-openai
// Docs: https://novapai.ai

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

func main() {
	config := openai.DefaultConfig("your-api-key")
	config.BaseURL = "https://api.novapai.ai/router/v1"
	client := openai.NewClientWithConfig(config)

	// ── Basic Chat ──────────────────────────────────────────
	basicChat(client)

	// ── Streaming ───────────────────────────────────────────
	streamChat(client)

	// ── Function Calling ────────────────────────────────────
	functionCalling(client)

	// ── JSON Mode ───────────────────────────────────────────
	jsonMode(client)
}

func basicChat(client *openai.Client) {
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "deepseek-v4-pro",
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: "You are a helpful assistant."},
				{Role: openai.ChatMessageRoleUser, Content: "Hello!"},
			},
		},
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(resp.Choices[0].Message.Content)
}

func streamChat(client *openai.Client) {
	stream, err := client.CreateChatCompletionStream(
		context.Background(),
		openai.ChatCompletionRequest{
			Model:  "deepseek-v4-pro",
			Stream: true,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleUser, Content: "Tell me a joke"},
			},
		},
	)
	if err != nil {
		fmt.Printf("Stream error: %v\n", err)
		return
	}
	defer stream.Close()

	for {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			fmt.Println()
			return
		}
		if err != nil {
			fmt.Printf("Stream recv error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(response.Choices[0].Delta.Content)
	}
}

func functionCalling(client *openai.Client) {
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "deepseek-v4-pro",
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleUser, Content: "What's the weather in Tokyo?"},
			},
			Tools: []openai.Tool{
				{
					Type: openai.ToolTypeFunction,
					Function: &openai.FunctionDefinition{
						Name:        "get_weather",
						Description: "Get current weather for a city",
						Parameters: map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"city": map[string]interface{}{
									"type":        "string",
									"description": "City name",
								},
							},
							"required": []string{"city"},
						},
					},
				},
			},
		},
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	tc := resp.Choices[0].Message.ToolCalls[0]
	fmt.Printf("Function: %s\n", tc.Function.Name)
	fmt.Printf("Args: %s\n", tc.Function.Arguments)

	// Continue with tool result
	result := `{"city":"Tokyo","temperature":22,"condition":"sunny"}`
	messages := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleUser, Content: "What's the weather in Tokyo?"},
		resp.Choices[0].Message,
		{Role: openai.ChatMessageRoleTool, Content: result, ToolCallID: tc.ID},
	}
	final, _ := client.CreateChatCompletion(context.Background(),
		openai.ChatCompletionRequest{Model: "deepseek-v4-pro", Messages: messages})
	fmt.Println(final.Choices[0].Message.Content)
}

func jsonMode(client *openai.Client) {
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "deepseek-v4-pro",
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: "Extract company info as JSON."},
				{Role: openai.ChatMessageRoleUser, Content: "Apple Inc. is based in Cupertino, founded in 1976."},
			},
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	var data map[string]interface{}
	json.Unmarshal([]byte(resp.Choices[0].Message.Content), &data)
	pretty, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(pretty))
}
