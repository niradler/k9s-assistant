// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

// This file contains minimal chat model definitions for the tview-based chat interface.
// The Bubble Tea implementation was removed to avoid import cycles.

// ChatModel represents a minimal chat model for compatibility.
type ChatModel struct {
	messages []*ChatMessage
}

// NewChatModel creates a new minimal chat model.
func NewChatModel() *ChatModel {
	return &ChatModel{
		messages: make([]*ChatMessage, 0),
	}
}
