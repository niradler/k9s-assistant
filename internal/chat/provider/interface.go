// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"context"

	"github.com/openai/openai-go/v2"
)

type ToolExecutor interface {
	Execute(command string) (string, error)
	NeedsApproval(command string) bool
	RequestApproval(command string, callback func(bool))
}

type LLMProvider interface {
	CreateChatCompletion(ctx context.Context, params openai.ChatCompletionNewParams) (*openai.ChatCompletion, error)
	Name() string
	IsConfigured() bool
	Configure(config *ProviderConfig) error
}

type ProviderConfig struct {
	APIKey   string
	BaseURL  string
	Model    string
	Executor ToolExecutor
}
