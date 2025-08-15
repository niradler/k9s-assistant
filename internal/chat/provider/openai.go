// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

type OpenAIProvider struct {
	client     *openai.Client
	executor   ToolExecutor
	model      string
	apiKey     string
	baseURL    string
	configured bool
}

func NewOpenAIProvider() *OpenAIProvider {
	return &OpenAIProvider{
		model: "bedrock-claude-3-5-sonnet",
	}
}

func (p *OpenAIProvider) Configure(config *ProviderConfig) error {
	p.apiKey = config.APIKey
	p.baseURL = config.BaseURL
	p.executor = config.Executor
	if config.Model != "" {
		p.model = config.Model
	}

	opts := []option.RequestOption{option.WithAPIKey(p.apiKey)}
	if p.baseURL != "" {
		opts = append(opts, option.WithBaseURL(p.baseURL))
	}

	client := openai.NewClient(opts...)
	p.client = &client
	p.configured = true
	return nil
}

func (p *OpenAIProvider) GetResponse(message string, k9sContext K9sContext) (string, error) {
	if !p.configured {
		return "", fmt.Errorf("provider not configured")
	}

	messages := p.buildMessages(message, k9sContext)

	params := openai.ChatCompletionNewParams{
		Model:     p.model,
		Messages:  messages,
		MaxTokens: openai.Int(8192),
	}

	ctx := context.Background()
	completion, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(completion.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	choice := completion.Choices[0]
	response := choice.Message.Content

	return response, nil
}

func (p *OpenAIProvider) buildMessages(userMessage string, k9sContext K9sContext) []openai.ChatCompletionMessageParamUnion {
	messages := []openai.ChatCompletionMessageParamUnion{}

	systemPrompt := GetSystemPrompt()
	messages = append(messages, openai.SystemMessage(systemPrompt))

	contextMessage := GetContextMessage(
		k9sContext.ClusterName,
		k9sContext.ContextName,
		k9sContext.CurrentNamespace,
		k9sContext.CurrentView,
	)
	messages = append(messages, openai.UserMessage(contextMessage))

	messages = append(messages, openai.UserMessage(userMessage))

	return messages
}

func (p *OpenAIProvider) Name() string {
	return "OpenAI"
}

func (p *OpenAIProvider) IsConfigured() bool {
	return p.configured
}
