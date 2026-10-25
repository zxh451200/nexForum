// Package ai provides unified AI service abstraction
package ai

import (
	"context"
	"time"

	"nexforum--git/pkg/database"
)

type AIProvider interface {
	Name() string
	Chat(ctx context.Context, messages []Message) (*Response, error)
	Embeddings(ctx context.Context, texts []string) ([][]float32, error)
}

type Message struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

type Response struct {
	Content string `json:"content"`
	Model   string `json:"model"`
	Usage   Usage  `json:"usage"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type AIService struct {
	defaultProvider AIProvider
	models          map[string]AIProvider
	timeout         time.Duration
}

func NewAIService(defaultProvider AIProvider) *AIService {
	return &AIService{
		defaultProvider: defaultProvider,
		models:          make(map[string]AIProvider),
		timeout:         30 * time.Second,
	}
}

func (s *AIService) RegisterProvider(name string, provider AIProvider) {
	s.models[name] = provider
}

func (s *AIService) Chat(ctx context.Context, messages []Message) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	return s.defaultProvider.Chat(ctx, messages)
}

func (s *AIService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	results, err := s.defaultProvider.Embeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, ErrNoResults
	}

	return results[0], nil
}

func (s *AIService) Summarize(ctx context.Context, content string) (string, error) {
	messages := []Message{
		{Role: "system", Content: "Summarize the following content concisely in one paragraph. Focus on key points."},
		{Role: "user", Content: content},
	}

	resp, err := s.Chat(ctx, messages)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

var ErrNoResults = fmt.Errorf("no embedding results returned")
