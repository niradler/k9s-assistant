// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package chat

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/derailed/k9s/internal/chat/provider"
	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/slogs"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

// ChatView represents the main chat interface.
type ChatView struct {
	*tview.Flex

	messageView *MarkdownTextView
	inputField  *tview.InputField
	statusBar   *tview.TextView
	actions     *ui.KeyActions
	styles      *config.Styles
	app         App
	k9sApp      K9sApp // Direct reference to k9s App
	provider    provider.LLMProvider

	messages []Message
	focused  string // "input" or "messages"
}

// NewChatView returns a new chat view.
func NewChatView(app App) *ChatView {
	cv := &ChatView{
		Flex:     tview.NewFlex(),
		app:      app,
		actions:  ui.NewKeyActions(),
		messages: make([]Message, 0),
		focused:  "input",
	}

	cv.setupComponents()
	cv.setupLayout()
	cv.bindKeys()

	// Provider will be initialized later when k9sApp is set

	return cv
}

// SetupProvider initializes the provider after k9s app is available
func (cv *ChatView) SetupProvider() {
	defer func() {
		if r := recover(); r != nil {
			cv.handleError(fmt.Errorf("panic in SetupProvider: %v", r))
		}
	}()

	// Create provider without passing k9s app
	llmProvider, err := provider.CreateProvider()
	if err != nil {
		cv.handleError(fmt.Errorf("failed to create provider: %w", err))
		return
	}
	cv.provider = llmProvider
}

func (cv *ChatView) setupComponents() {
	// Message view (scrollable, read-only) - using our custom MarkdownTextView
	cv.messageView = NewMarkdownTextView()
	cv.messageView.SetBorder(true)
	cv.messageView.SetTitle(" Messages ")

	// Input field
	cv.inputField = tview.NewInputField()
	cv.inputField.SetLabel("You: ")
	cv.inputField.SetFieldWidth(0) // Use all available width
	cv.inputField.SetBorder(true)
	cv.inputField.SetTitle(" Type your message (Enter to send) ")

	// Status bar
	cv.statusBar = tview.NewTextView()
	cv.statusBar.SetDynamicColors(true)
	cv.statusBar.SetText("Ready • Tab: switch focus • Ctrl+L: clear")
	cv.statusBar.SetTextAlign(tview.AlignCenter)
}

func (cv *ChatView) setupLayout() {
	cv.SetDirection(tview.FlexRow)

	// Full-screen optimized layout with more space for messages
	// Message view (takes most space) - optimized for full-screen
	cv.AddItem(cv.messageView, 0, 10, false)

	// Input field - slightly larger for better visibility
	cv.AddItem(cv.inputField, 4, 1, true)

	// Status bar
	cv.AddItem(cv.statusBar, 1, 1, false)
}

// Init initializes the chat view.
func (cv *ChatView) Init(ctx context.Context) error {
	cv.inputField.SetInputCapture(cv.inputCapture)
	// Set up chat handler for special keys while preserving scrolling
	cv.messageView.SetChatHandler(cv.messageCapture)

	return nil
}

// StylesChanged updates the component styles.
func (cv *ChatView) StylesChanged(s *config.Styles) {
	cv.styles = s

	// Apply styles to components
	bgColor := s.BgColor()
	borderColor := s.Frame().Border.FgColor.Color()
	titleColor := s.Frame().Title.FgColor.Color()

	cv.SetBackgroundColor(bgColor)

	cv.messageView.SetBackgroundColor(bgColor)
	cv.messageView.SetBorderColor(borderColor)
	cv.messageView.SetTitleColor(titleColor)

	cv.inputField.SetBackgroundColor(bgColor)
	cv.inputField.SetBorderColor(borderColor)
	cv.inputField.SetTitleColor(titleColor)
	cv.inputField.SetFieldBackgroundColor(bgColor)

	cv.statusBar.SetBackgroundColor(bgColor)
	cv.statusBar.SetTextColor(s.FgColor())
}

func (cv *ChatView) bindKeys() {
	cv.actions.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("Send Message", cv.sendMessage, true),
		tcell.KeyTab:   ui.NewKeyAction("Switch Focus", cv.switchFocus, true),
		tcell.KeyCtrlL: ui.NewKeyAction("Clear Chat", cv.clearChat, true),
	})
}

func (cv *ChatView) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		cv.sendMessage(event)
		return nil
	case tcell.KeyTab:
		cv.switchFocus(event)
		return nil
	case tcell.KeyCtrlL:
		cv.clearChat(event)
		return nil
	case tcell.KeyUp, tcell.KeyDown:
		// When typing, up/down should switch to message browsing
		if cv.focused == "input" {
			cv.focused = "messages"
			cv.app.SetFocus(cv.messageView)
			cv.statusBar.SetText("📖 Browsing messages • ⇥: to input • ⏎: type • ↑↓: scroll")
			// Let the message view handle the up/down
			return event
		}
	}
	return event
}

func (cv *ChatView) messageCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		// Enter while browsing = go back to input to type
		cv.focused = "input"
		cv.app.SetFocus(cv.inputField)
		cv.statusBar.SetText("💬 Typing mode • ⇥: to messages • ↑↓: browse • ⏎: send")
		return nil
	case tcell.KeyTab:
		cv.switchFocus(event)
		return nil
	case tcell.KeyCtrlL:
		cv.clearChat(event)
		return nil
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgUp, tcell.KeyPgDn:
		// Return the event to let MarkdownTextView handle scrolling
		return event
	}
	return event
}

// Focus management
func (cv *ChatView) Focus(delegate func(p tview.Primitive)) {
	if cv.focused == "input" {
		delegate(cv.inputField)
	} else {
		delegate(cv.messageView)
	}
}

func (cv *ChatView) HasFocus() bool {
	return cv.inputField.HasFocus() || cv.messageView.HasFocus()
}

// Message handling
func (cv *ChatView) AddUserMessage(content string) {
	msg := Message{
		ID:        fmt.Sprintf("user_%d", time.Now().UnixNano()),
		Content:   content,
		Type:      MessageTypeUser,
		Timestamp: time.Now(),
	}
	cv.messages = append(cv.messages, msg)
	cv.renderMessage(msg)
}

func (cv *ChatView) AddBotMessage(content string) {
	msg := Message{
		ID:        fmt.Sprintf("bot_%d", time.Now().UnixNano()),
		Content:   content,
		Type:      MessageTypeAssistant,
		Timestamp: time.Now(),
	}
	cv.messages = append(cv.messages, msg)
	cv.renderMessage(msg)
}

func (cv *ChatView) renderMessage(msg Message) {
	timestamp := msg.Timestamp.Format("15:04")

	// Create a complete markdown message including header
	var messageMarkdown string
	switch msg.Type {
	case MessageTypeUser:
		messageMarkdown = fmt.Sprintf("**👤 You** _%s_\n\n%s\n\n", timestamp, msg.Content)
	case MessageTypeAssistant:
		messageMarkdown = fmt.Sprintf("**🤖 Assistant** _%s_\n\n%s\n\n", timestamp, msg.Content)
	case MessageTypeSystem:
		messageMarkdown = fmt.Sprintf("**ℹ️ System** _%s_\n\n%s\n\n", timestamp, msg.Content)
	case MessageTypeError:
		messageMarkdown = fmt.Sprintf("**❌ Error** _%s_\n\n%s\n\n", timestamp, msg.Content)
	}

	// Render everything as markdown for consistent, beautiful formatting
	cv.messageView.AddMarkdown(messageMarkdown)

	// Scroll to bottom
	cv.messageView.ScrollToEnd()
}

// Command handlers
func (cv *ChatView) sendMessage(evt *tcell.EventKey) *tcell.EventKey {
	defer func() {
		if r := recover(); r != nil {
			cv.handleError(fmt.Errorf("panic in sendMessage: %v", r))
		}
	}()

	text := strings.TrimSpace(cv.inputField.GetText())
	if text == "" {
		return nil
	}

	slog.Info("Chat: Starting message send", slogs.Component, "chat", "message", text)

	// Validate provider exists
	if cv.provider == nil {
		slog.Error("Chat: Provider not initialized", slogs.Component, "chat")
		cv.handleError(fmt.Errorf("chat provider not initialized"))
		return nil
	}
	slog.Info("Chat: Provider validated", slogs.Component, "chat", "provider", cv.provider.Name())

	// Add user message with error handling
	if err := cv.safeAddUserMessage(text); err != nil {
		slog.Error("Chat: Failed to add user message", slogs.Component, "chat", slogs.Error, err)
		cv.handleError(fmt.Errorf("failed to add user message: %w", err))
		return nil
	}
	slog.Info("Chat: User message added", slogs.Component, "chat")

	// Clear input
	cv.inputField.SetText("")

	// Update status
	cv.statusBar.SetText("🤔 Thinking...")
	slog.Info("Chat: Status updated to thinking", slogs.Component, "chat")

	// Get response from provider (async) with comprehensive error handling
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("Chat: Panic in provider call", slogs.Component, "chat", "panic", r)
				cv.app.QueueUpdateDraw(func() {
					cv.handleError(fmt.Errorf("panic in provider call: %v", r))
				})
			}
		}()

		slog.Info("Chat: Starting async provider call", slogs.Component, "chat")

		var response string
		var err error

		// Get context safely
		ctx, ctxErr := cv.safeGetK9sContext()
		if ctxErr != nil {
			slog.Error("Chat: Failed to get k9s context", slogs.Component, "chat", slogs.Error, ctxErr)
			err = fmt.Errorf("failed to get k9s context: %w", ctxErr)
		} else {
			slog.Info("Chat: Got k9s context, calling provider", slogs.Component, "chat", "namespace", ctx.CurrentNamespace)
			// Call provider with timeout
			response, err = cv.provider.GetResponse(text, ctx)
			slog.Info("Chat: Provider call completed", slogs.Component, "chat", "hasError", err != nil, "responseLength", len(response))
		}

		slog.Info("Chat: Queueing UI update", slogs.Component, "chat")
		cv.app.QueueUpdateDraw(func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Error("Chat: Panic in UI update", slogs.Component, "chat", "panic", r)
					cv.handleError(fmt.Errorf("panic in UI update: %v", r))
				}
			}()

			slog.Info("Chat: Processing UI update", slogs.Component, "chat")
			if err != nil {
				slog.Error("Chat: Provider error", slogs.Component, "chat", slogs.Error, err)
				cv.handleError(err)
			} else {
				slog.Info("Chat: Adding bot message", slogs.Component, "chat")
				if err := cv.safeAddBotMessage(response); err != nil {
					slog.Error("Chat: Failed to add bot message", slogs.Component, "chat", slogs.Error, err)
					cv.handleError(fmt.Errorf("failed to add bot message: %w", err))
				} else {
					slog.Info("Chat: Bot message added successfully", slogs.Component, "chat")
				}
			}
			cv.statusBar.SetText("Ready • Tab: switch focus • Ctrl+L: clear")
			slog.Info("Chat: UI update completed", slogs.Component, "chat")
		})
	}()

	slog.Info("Chat: Message send initiated", slogs.Component, "chat")
	return nil
}

func (cv *ChatView) switchFocus(evt *tcell.EventKey) *tcell.EventKey {
	if cv.focused == "input" {
		cv.focused = "messages"
		cv.app.SetFocus(cv.messageView)
		cv.statusBar.SetText("📖 Browsing messages • ⇥: to input • ⏎: type • ↑↓: scroll")
	} else {
		cv.focused = "input"
		cv.app.SetFocus(cv.inputField)
		cv.statusBar.SetText("💬 Typing mode • ⇥: to messages • ↑↓: browse • ⏎: send")
	}
	return nil
}

func (cv *ChatView) clearChat(evt *tcell.EventKey) *tcell.EventKey {
	cv.messages = make([]Message, 0)
	cv.messageView.Clear()
	cv.statusBar.SetText("Chat cleared! Ready for new conversation")
	return nil
}

// GetK9sContext returns the current k9s context for testing
func (cv *ChatView) GetK9sContext() provider.K9sContext {
	return cv.getK9sContext()
}

func (cv *ChatView) getK9sContext() provider.K9sContext {
	ctx := provider.K9sContext{
		CurrentNamespace: cv.getCurrentNamespace(),
		CurrentView:      cv.getCurrentView(),
		ClusterName:      cv.getClusterName(),
		ContextName:      cv.getActiveContextName(),
	}

	return ctx
}

func (cv *ChatView) getCurrentNamespace() string {
	if cv.k9sApp == nil {
		return "default"
	}

	// Use reflection helper to access Config.ActiveNamespace()
	return cv.callConfigMethod("ActiveNamespace", "default")
}

func (cv *ChatView) getCurrentView() string {
	if cv.k9sApp == nil {
		return "unknown"
	}

	// Use reflection helper to access Config.ActiveView()
	return cv.callConfigMethod("ActiveView", "unknown")
}

func (cv *ChatView) getClusterName() string {
	if cv.k9sApp == nil {
		return "unknown"
	}

	// Get cluster name through Conn().Config().CurrentClusterName()
	if app, ok := cv.k9sApp.(interface {
		Conn() interface {
			Config() interface{ CurrentClusterName() (string, error) }
		}
	}); ok {
		if conn := app.Conn(); conn != nil {
			if config := conn.Config(); config != nil {
				if name, err := config.CurrentClusterName(); err == nil {
					return name
				}
			}
		}
	}
	return "unknown"
}

func (cv *ChatView) getActiveContextName() string {
	if cv.k9sApp == nil {
		return "default"
	}

	// Use a simple helper to access Config.K9s.ActiveContextName()
	return cv.callConfigK9sMethod("ActiveContextName", "default")
}

// Helper to call methods on Config field via reflection (simple and safe)
func (cv *ChatView) callConfigMethod(methodName, defaultValue string) string {
	defer func() {
		if r := recover(); r != nil {
			// Silently fail on any reflection errors
		}
	}()

	if cv.k9sApp == nil {
		return defaultValue
	}

	appVal := reflect.ValueOf(cv.k9sApp)
	if !appVal.IsValid() || appVal.IsNil() {
		return defaultValue
	}

	// Dereference pointer if needed
	if appVal.Kind() == reflect.Ptr {
		appVal = appVal.Elem()
	}

	// Get Config field
	configField := appVal.FieldByName("Config")
	if !configField.IsValid() || !configField.CanInterface() {
		return defaultValue
	}

	// Call method on Config
	method := configField.MethodByName(methodName)
	if !method.IsValid() {
		return defaultValue
	}

	result := method.Call(nil)
	if len(result) > 0 && result[0].IsValid() && result[0].Kind() == reflect.String {
		return result[0].String()
	}

	return defaultValue
}

// Helper to call methods on Config.K9s field via reflection (simple and safe)
func (cv *ChatView) callConfigK9sMethod(methodName, defaultValue string) string {
	defer func() {
		if r := recover(); r != nil {
			// Silently fail on any reflection errors
		}
	}()

	if cv.k9sApp == nil {
		return defaultValue
	}

	appVal := reflect.ValueOf(cv.k9sApp)
	if !appVal.IsValid() || appVal.IsNil() {
		return defaultValue
	}

	// Dereference pointer if needed
	if appVal.Kind() == reflect.Ptr {
		appVal = appVal.Elem()
	}

	// Get Config field
	configField := appVal.FieldByName("Config")
	if !configField.IsValid() || !configField.CanInterface() {
		return defaultValue
	}

	// Get K9s field from Config
	k9sField := configField.FieldByName("K9s")
	if !k9sField.IsValid() || !k9sField.CanInterface() {
		return defaultValue
	}

	// Call method on Config.K9s
	method := k9sField.MethodByName(methodName)
	if !method.IsValid() {
		return defaultValue
	}

	result := method.Call(nil)
	if len(result) > 0 && result[0].IsValid() && result[0].Kind() == reflect.String {
		return result[0].String()
	}

	return defaultValue
}

// Safe helper methods with error handling
func (cv *ChatView) safeGetK9sContext() (provider.K9sContext, error) {
	defer func() {
		if r := recover(); r != nil {
			// Return default context on panic
		}
	}()

	if cv.app == nil {
		return provider.K9sContext{
			CurrentNamespace: "default",
			CurrentView:      "unknown",
			ClusterName:      "unknown",
			ContextName:      "default",
		}, fmt.Errorf("app is nil")
	}

	return cv.getK9sContext(), nil
}

func (cv *ChatView) safeAddUserMessage(content string) error {
	defer func() {
		if r := recover(); r != nil {
			// Silently fail on panic
		}
	}()

	if content == "" {
		return fmt.Errorf("empty message content")
	}

	cv.AddUserMessage(content)
	return nil
}

func (cv *ChatView) safeAddBotMessage(content string) error {
	defer func() {
		if r := recover(); r != nil {
			// Silently fail on panic
		}
	}()

	if content == "" {
		content = "I received an empty response. Please try again."
	}

	cv.AddBotMessage(content)
	return nil
}

func (cv *ChatView) handleError(err error) {
	defer func() {
		if r := recover(); r != nil {
			// Last resort - can't even handle the error properly
			cv.statusBar.SetText("Critical error occurred")
		}
	}()

	if err == nil {
		return
	}

	// Show detailed error in chat
	errorMsg := fmt.Sprintf("**❌ Error Details:**\n\n```\n%v\n```\n\n**Possible causes:**\n- Network connection issue with proxy at localhost:4000\n- LLM provider configuration problem\n- Invalid API response format\n\n**Troubleshooting:**\n1. Check if your proxy is running on localhost:4000\n2. Verify OPENAI_API_KEY and OPENAI_BASE_URL\n3. Try sending a simpler message", err)
	cv.AddErrorMessage(errorMsg)

	// Update status bar with more detail
	errText := err.Error()
	if len(errText) > 50 {
		errText = errText[:50] + "..."
	}
	cv.statusBar.SetText(fmt.Sprintf("❌ Error: %s", errText))

	// Enhanced logging for debugging
	fmt.Printf("\n=== CHAT ERROR DETAILS ===\n")
	fmt.Printf("Error: %v\n", err)
	fmt.Printf("Provider initialized: %t\n", cv.provider != nil)
	if cv.provider != nil {
		fmt.Printf("Provider name: %s\n", cv.provider.Name())
		fmt.Printf("Provider configured: %t\n", cv.provider.IsConfigured())
	}

	// Check proxy connectivity
	proxyStatus := cv.checkProxyConnection()
	fmt.Printf("Proxy status: %s\n", proxyStatus)
	fmt.Printf("=========================\n\n")
}

func (cv *ChatView) AddErrorMessage(content string) {
	defer func() {
		if r := recover(); r != nil {
			// Can't even add error message - update status bar instead
			cv.statusBar.SetText("Critical error - check logs")
		}
	}()

	msg := Message{
		ID:        fmt.Sprintf("error_%d", time.Now().UnixNano()),
		Content:   content,
		Type:      MessageTypeError,
		Timestamp: time.Now(),
	}
	cv.messages = append(cv.messages, msg)
	cv.renderMessage(msg)
}

func (cv *ChatView) checkProxyConnection() string {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://localhost:4000")
	if err != nil {
		return fmt.Sprintf("❌ Unreachable (%v)", err)
	}
	defer resp.Body.Close()
	return fmt.Sprintf("✅ Reachable (status: %d)", resp.StatusCode)
}
