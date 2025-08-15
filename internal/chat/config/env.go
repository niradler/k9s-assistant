// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"os"
	"strconv"
	"time"

	"github.com/derailed/k9s/internal/chat/provider"
	"github.com/derailed/k9s/internal/chat/tool"
	"github.com/derailed/k9s/internal/view"
)

const (
	// Environment variables
	EnvOpenAIAPIKey    = "OPENAI_API_KEY"
	EnvOpenAIBaseURL   = "OPENAI_BASE_URL"
	EnvChatModel       = "K9S_CHAT_MODEL"
	EnvChatTemperature = "K9S_CHAT_TEMPERATURE"
	EnvChatMaxTokens   = "K9S_CHAT_MAX_TOKENS"
	EnvChatTimeout     = "K9S_CHAT_TIMEOUT"
)

// LoadFromEnv loads configuration from environment variables.
func LoadFromEnv(app *view.App, context provider.K9sContext) *provider.ProviderConfig {
	config := &provider.ProviderConfig{
		APIKey:   os.Getenv(EnvOpenAIAPIKey),
		BaseURL:  os.Getenv(EnvOpenAIBaseURL),
		Model:    getEnvOrDefault(EnvChatModel, "gpt-4"),
		Timeout:  parseDuration(EnvChatTimeout, 30*time.Second),
		Executor: tool.NewKubectlExecutor(app),
		Context:  context,
	}

	return config
}

// IsOpenAIConfigured checks if OpenAI API key is available.
func IsOpenAIConfigured() bool {
	return os.Getenv(EnvOpenAIAPIKey) != ""
}

// ShouldUseMockProvider determines if mock provider should be used.
func ShouldUseMockProvider() bool {
	return !IsOpenAIConfigured()
}

// getEnvOrDefault returns the environment variable value or a default.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseDuration parses a duration from environment variable or returns default.
func parseDuration(key string, defaultValue time.Duration) time.Duration {
	if durationStr := os.Getenv(key); durationStr != "" {
		if duration, err := time.ParseDuration(durationStr); err == nil {
			return duration
		}
	}
	return defaultValue
}

// parseFloat parses a float from environment variable or returns default.
func parseFloat(key string, defaultValue float64) float64 {
	if floatStr := os.Getenv(key); floatStr != "" {
		if value, err := strconv.ParseFloat(floatStr, 64); err == nil {
			return value
		}
	}
	return defaultValue
}

// parseInt parses an int from environment variable or returns default.
func parseInt(key string, defaultValue int) int {
	if intStr := os.Getenv(key); intStr != "" {
		if value, err := strconv.Atoi(intStr); err == nil {
			return value
		}
	}
	return defaultValue
}
