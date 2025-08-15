// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package chat

import (
	"time"

	"github.com/derailed/tview"
)

// MessageType represents the type of message.
type MessageType int

const (
	MessageTypeUser MessageType = iota
	MessageTypeAssistant
	MessageTypeSystem
	MessageTypeError
)

// Message represents a chat message.
type Message struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Type      MessageType            `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// App interface for k9s app integration.
type App interface {
	QueueUpdateDraw(func())
	SetFocus(tview.Primitive)
	ToggleChat()
	SwitchFocus()
	GetCurrentNamespace() string
	GetCurrentView() string
	GetClusterName() string
	GetActiveContextName() string
}

// appWrapper implements App interface for k9s integration
type appWrapper struct {
	application *tview.Application
	factory     interface{} // watch.Factory, but we'll keep it generic for now
}

func (a *appWrapper) QueueUpdateDraw(f func()) {
	if a.application != nil {
		a.application.QueueUpdateDraw(f)
	}
}

func (a *appWrapper) SetFocus(p tview.Primitive) {
	if a.application != nil {
		a.application.SetFocus(p)
	}
}

func (a *appWrapper) ToggleChat() {
	// This will be called by the main app's toggle mechanism
}

func (a *appWrapper) SwitchFocus() {
	// This will be called by the main app's focus switching
}

func (a *appWrapper) GetCurrentNamespace() string {
	return "default" // Placeholder - will be properly implemented
}

func (a *appWrapper) GetCurrentView() string {
	return "main" // Placeholder - will be properly implemented
}

func (a *appWrapper) GetClusterName() string {
	return "k9s-cluster" // Placeholder - will be properly implemented
}

func (a *appWrapper) GetActiveContextName() string {
	return "default-context" // Placeholder - will be properly implemented
}

type k9sAppAdapter struct {
	realApp interface{}
}

func NewK9sAppAdapter(realApp interface{}) App {
	return &k9sAppAdapter{realApp: realApp}
}

func (a *k9sAppAdapter) QueueUpdateDraw(f func()) {
	if app, ok := a.realApp.(interface{ QueueUpdateDraw(func()) }); ok {
		app.QueueUpdateDraw(f)
	}
}

func (a *k9sAppAdapter) SetFocus(p tview.Primitive) {
	if app, ok := a.realApp.(interface{ SetFocus(tview.Primitive) }); ok {
		app.SetFocus(p)
	}
}

func (a *k9sAppAdapter) ToggleChat() {
	// This will be called by the main app's toggle mechanism
}

func (a *k9sAppAdapter) SwitchFocus() {
	// This will be implemented for focus switching
}

func (a *k9sAppAdapter) GetCurrentNamespace() string {
	if app, ok := a.realApp.(interface{ GetCurrentNamespace() string }); ok {
		return app.GetCurrentNamespace()
	}
	return "default"
}

func (a *k9sAppAdapter) GetCurrentView() string {
	if app, ok := a.realApp.(interface{ GetCurrentView() string }); ok {
		return app.GetCurrentView()
	}
	return "unknown"
}

func (a *k9sAppAdapter) GetClusterName() string {
	if app, ok := a.realApp.(interface{ GetClusterName() string }); ok {
		return app.GetClusterName()
	}
	return "unknown"
}

func (a *k9sAppAdapter) GetActiveContextName() string {
	if app, ok := a.realApp.(interface{ GetActiveContextName() string }); ok {
		return app.GetActiveContextName()
	}
	return "default"
}
