package main

import (
	"context"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: OPENAI_API_KEY environment variable not set")
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Println("usage: mycli <name>")
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "hello":
		name := os.Args[2]
		fmt.Printf("Hello %s\n", name)
	case "copy":
		srcPath := os.Args[2]
		destPath := os.Args[3]
		content, err := os.ReadFile(srcPath)
		if err != nil {
			fmt.Println("Error reading source file:", err)
			os.Exit(1)
		}
		translatedText := call_AOAI(string(content))
		err = os.WriteFile(destPath, []byte(translatedText), 0644)
		if err != nil {
			fmt.Println("Error writing to destination file:", err)
			os.Exit(1)
		}

		fmt.Printf("Copied %s to %s\n", srcPath, destPath)
	default:
		fmt.Println("Unknown command")
	}
}

func call_AOAI(srcFile string) string {
	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("BASE_URL")
	client := openai.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey(apiKey),
	)
	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage("You are a translator. Plaese translate the following English text to Japanese."),
			openai.UserMessage(srcFile),
		},
		Model: os.Getenv("MODEL_NAME"), // Azureでのデプロイメント名
	})
	if err != nil {
		fmt.Println("Error creating chat completion:", err)
		os.Exit(1)
	}
	return chatCompletion.Choices[0].Message.Content
}
