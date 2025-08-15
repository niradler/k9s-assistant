// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/derailed/k9s/internal/chat/tool"
	"github.com/derailed/k9s/internal/slogs"
)

func CreateProvider() (LLMProvider, error) {
	if shouldUseMockProvider() {
		slog.Info("Using mock provider for chat demo",
			slogs.Component, "chat",
			"provider", "mock",
		)
		return createMockProvider()
	} else {
		slog.Info("Using OpenAI provider for chat",
			slogs.Component, "chat",
			"provider", "openai",
		)
		return createOpenAIProvider()
	}
}

func createMockProvider() (LLMProvider, error) {
	provider := NewMockProvider()

	config := &ProviderConfig{
		Model:    "mock-k9s-assistant",
		Executor: tool.NewKubectlExecutor(nil),
	}

	if err := provider.Configure(config); err != nil {
		return nil, fmt.Errorf("failed to configure mock provider: %w", err)
	}

	slog.Info("Mock provider configured successfully",
		slogs.Component, "chat",
		"provider", provider.Name(),
	)

	return provider, nil
}

func createOpenAIProvider() (LLMProvider, error) {
	provider := NewOpenAIProvider()

	config := &ProviderConfig{
		APIKey:   os.Getenv("OPENAI_API_KEY"),
		BaseURL:  os.Getenv("OPENAI_BASE_URL"),
		Model:    getEnvOrDefault("K9S_CHAT_MODEL", "gpt-4"),
		Executor: tool.NewKubectlExecutor(nil),
	}

	if err := provider.Configure(config); err != nil {
		slog.Error("Failed to configure OpenAI provider, falling back to mock",
			slogs.Error, err,
			slogs.Component, "chat",
		)
		return createMockProvider()
	}

	slog.Info("OpenAI provider configured successfully",
		slogs.Component, "chat",
		"provider", provider.Name(),
		"model", config.Model,
	)

	return provider, nil
}

func shouldUseMockProvider() bool {
	return os.Getenv("OPENAI_API_KEY") == ""
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
