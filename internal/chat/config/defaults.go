// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"time"

	"github.com/derailed/k9s/internal/chat/provider"
)

// Default configuration values
const (
	DefaultModel       = "bedrock-claude-3-5-sonnet"
	DefaultBaseURL     = "http://localhost:4000"
	DefaultAPIKey      = "sk-test-123"
	DefaultTemperature = 0.7
	DefaultMaxTokens   = 8192
	DefaultTimeout     = 30 * time.Second
	DefaultMaxHistory  = 50
)

// GetDefaultConfig returns default provider config.
func GetDefaultConfig() *provider.ProviderConfig {
	return &provider.ProviderConfig{
		Model:   DefaultModel,
		APIKey:  DefaultAPIKey,
		BaseURL: DefaultBaseURL,
	}
}

// ValidateConfig validates and corrects provider config.
func ValidateConfig(config *provider.ProviderConfig) *provider.ProviderConfig {
	if config == nil {
		return GetDefaultConfig()
	}

	validated := &provider.ProviderConfig{
		Model:    config.Model,
		APIKey:   config.APIKey,
		BaseURL:  config.BaseURL,
		Executor: config.Executor,
	}

	// Validate model
	if validated.Model == "" {
		validated.Model = DefaultModel
	}

	// Validate API key
	if validated.APIKey == "" {
		validated.APIKey = DefaultAPIKey
	}

	// Validate Base URL
	if validated.BaseURL == "" {
		validated.BaseURL = DefaultBaseURL
	}

	return validated
}
