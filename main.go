// NovaPAI Go SDK Example
// Install: go get github.com/sashabaranov/go-openai
// Docs: https://api.novapai.ai

package main

import (
	"context"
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
