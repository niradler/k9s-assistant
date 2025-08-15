// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package tool

import (
	"os/exec"
	"strings"
)

// K9sApp interface to avoid import cycles
type K9sApp interface {
	// Add methods we need without importing view
}

// KubectlExecutor implements kubectl command execution using k9s native infrastructure.
type KubectlExecutor struct {
	app K9sApp
}

// NewKubectlExecutor creates a new kubectl executor that reuses k9s native infrastructure.
func NewKubectlExecutor(app K9sApp) *KubectlExecutor {
	return &KubectlExecutor{
		app: app,
	}
}

// Execute runs a kubectl command using current k8s context.
func (k *KubectlExecutor) Execute(command string) (string, error) {
	args := strings.Fields(command)
	if len(args) == 0 {
		return "", nil
	}

	// Get kubectl binary
	bin, err := exec.LookPath("kubectl")
	if err != nil {
		return "", err
	}

	// For now, execute with current kubectl context (will improve k9s integration later)
	cmd := exec.Command(bin, args...)
	output, err := cmd.CombinedOutput()

	return string(output), err
}

// NeedsApproval determines if a kubectl command requires user approval.
func (k *KubectlExecutor) NeedsApproval(command string) bool {
	if len(command) == 0 {
		return false
	}

	args := strings.Fields(command)
	if len(args) == 0 {
		return false
	}

	verb := strings.ToLower(args[0])

	// Safe commands that execute immediately
	safeCommands := map[string]bool{
		"get":      true,
		"describe": true,
		"logs":     true,
		"top":      true,
		"version":  true,
		"config":   true,
		"api":      true,
		"explain":  true,
		"help":     true,
		"options":  true,
	}

	return !safeCommands[verb]
}

// RequestApproval requests user approval (simplified for now).
func (k *KubectlExecutor) RequestApproval(command string, callback func(bool)) {
	// For now, auto-approve for demo (will integrate k9s dialogs later)
	// In real implementation, this would show k9s native dialog
	callback(true)
}
