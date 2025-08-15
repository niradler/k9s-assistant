// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/derailed/k9s/internal/slogs"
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
	slog.Info("OpenAI: Configuring provider", slogs.Component, "openai", "baseURL", config.BaseURL, "model", config.Model)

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

	slog.Info("OpenAI: Provider configured successfully", slogs.Component, "openai")
	return nil
}

func (p *OpenAIProvider) GetResponse(message string, k9sContext K9sContext) (string, error) {
	slog.Info("OpenAI: Starting GetResponse", slogs.Component, "openai", "configured", p.configured, "message", message)

	if !p.configured {
		slog.Error("OpenAI: Provider not configured", slogs.Component, "openai")
		return "", fmt.Errorf("provider not configured")
	}

	messages := p.buildMessages(message, k9sContext)
	slog.Info("OpenAI: Built messages", slogs.Component, "openai", "messageCount", len(messages))

	params := openai.ChatCompletionNewParams{
		Model:     p.model,
		Messages:  messages,
		MaxTokens: openai.Int(150),
	}

	slog.Info("OpenAI: Making API call", slogs.Component, "openai", "model", p.model, "baseURL", p.baseURL)
	ctx := context.Background()
	completion, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		slog.Error("OpenAI: API call failed", slogs.Component, "openai", slogs.Error, err)
		return "", fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(completion.Choices) == 0 {
		slog.Error("OpenAI: No choices in response", slogs.Component, "openai")
		return "", fmt.Errorf("no response from LLM")
	}

	response := completion.Choices[0].Message.Content
	slog.Info("OpenAI: API call successful", slogs.Component, "openai", "responseLength", len(response))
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
