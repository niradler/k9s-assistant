// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

type ToolExecutor interface {
	Execute(command string) (string, error)
	NeedsApproval(command string) bool
	RequestApproval(command string, callback func(bool))
}

type LLMProvider interface {
	GetResponse(message string, k9sContext K9sContext) (string, error)
	Name() string
	IsConfigured() bool
	Configure(config *ProviderConfig) error
}

type K9sContext struct {
	ClusterName      string
	ContextName      string
	CurrentNamespace string
	CurrentView      string
	SelectedItem     string
	SelectedItems    []string
	ActiveFilters    []string
}

// K9sApp defines the minimal interface we need from k9s App
// This avoids import cycles while maintaining type safety
type K9sApp interface {
	// Config access
	Config() K9sConfig
	// Connection access
	Conn() K9sConnection
}

type K9sConfig interface {
	ActiveNamespace() string
	ActiveView() string
	ActiveContextName() string
}

type K9sConnection interface {
	Config() K9sClientConfig
}

type K9sClientConfig interface {
	CurrentClusterName() (string, error)
}
type ProviderConfig struct {
	APIKey   string
	BaseURL  string
	Model    string
	Executor ToolExecutor
	K9sApp   K9sApp
}
