package aiclients

import (
	"context"
	"io"
	"log"

	"github.com/revrost/go-openrouter"
)

func Response(request, model, api_key string) string {
	client := openrouter.NewClient(api_key)

	stream, err := client.CreateChatCompletionStream(
		context.Background(), openrouter.ChatCompletionRequest{
			Model: model,
			Messages: []openrouter.ChatCompletionMessage{
				openrouter.UserMessage(request),
			},
			Stream: true,
		},
	)
	if err != nil {
		log.Printf("stream error: %v", err)
		return ""
	}
	defer stream.Close()
	var result string

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			log.Printf("recv error: %v", err)
			break
		}
		if len(chunk.Choices) > 0 {
			result += chunk.Choices[0].Delta.Content
		}
	}

	return result
}
