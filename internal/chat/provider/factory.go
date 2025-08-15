// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"fmt"
	"os"

	"github.com/derailed/k9s/internal/chat/tool"
)

func CreateProvider() (LLMProvider, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		apiKey = "sk-test-123"
	}

	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:4000"
	}

	model := os.Getenv("K9S_CHAT_MODEL")
	if model == "" {
		model = "bedrock-claude-3-5-sonnet"
	}

	executor := &tool.KubectlExecutor{}

	config := &ProviderConfig{
		APIKey:   apiKey,
		BaseURL:  baseURL,
		Model:    model,
		Executor: executor,
	}

	provider := NewOpenAIProvider()
	if err := provider.Configure(config); err != nil {
		return nil, fmt.Errorf("failed to configure OpenAI provider: %w", err)
	}

	return provider, nil
}
