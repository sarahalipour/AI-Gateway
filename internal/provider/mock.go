package provider

import (
	"context"
	"time"
)

type ChatResponse struct {
	Model  string
	Reply  string
	Tokens int
}

type ChatProvider interface {
	Chat(ctx context.Context, model, prompt string) (ChatResponse, error)
}

type MockProvider struct {
	Delay time.Duration
}

func (p *MockProvider) Chat(ctx context.Context, model, prompt string) (ChatResponse, error) {
	select {
	case <-time.After(p.Delay):
		return ChatResponse{
			Model:  model,
			Reply:  "Mock LLM response: " + prompt,
			Tokens: len(prompt),
		}, nil

	case <-ctx.Done():
		return ChatResponse{}, ctx.Err()
	}
}