// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package provider

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/openai/openai-go/v2"
)

type MockProvider struct {
	configured bool
	model      string
	callCount  int
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
		model: "mock-k9s-assistant",
	}
}

func (p *MockProvider) Name() string {
	return "mock"
}

func (p *MockProvider) IsConfigured() bool {
	return p.configured
}

func (p *MockProvider) Configure(config *ProviderConfig) error {
	if config.Model != "" {
		p.model = config.Model
	}
	p.configured = true
	return nil
}

func (p *MockProvider) CreateChatCompletion(ctx context.Context, params openai.ChatCompletionNewParams) (*openai.ChatCompletion, error) {
	if !p.configured {
		return nil, fmt.Errorf("mock provider not configured")
	}

	userMsg := "demo message"

	content := p.generateMockResponse(userMsg)
	p.callCount++

	return &openai.ChatCompletion{
		ID:      fmt.Sprintf("chatcmpl-mock-%d", time.Now().Unix()),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   p.model,
		Choices: []openai.ChatCompletionChoice{{
			Index: 0,
			Message: openai.ChatCompletionMessage{
				Role:    "assistant",
				Content: content,
			},
			FinishReason: "stop",
		}},
		Usage: openai.CompletionUsage{
			PromptTokens:     50,
			CompletionTokens: 100,
			TotalTokens:      150,
		},
	}, nil
}

func (p *MockProvider) generateMockResponse(userMsg string) string {
	switch p.callCount {
	case 0:

		return `🤖 **K9s Mock Assistant Ready!**

I'm a demo chat assistant integrated with k9s. I can help you with Kubernetes operations!

**Demo Features:**
- 🎯 Context awareness (I know your current cluster/namespace)
- ⚡ kubectl command execution (with approval for dangerous operations)
- 🛡️ Safety system (approval dialogs for delete/modify operations)
- 📚 Educational explanations

**Try asking me to:**
- "Create a test pod"
- "Show me the pods"
- "Delete the demo pod"

Ready to help! 🚀`

	case 1:

		if strings.Contains(userMsg, "create") || strings.Contains(userMsg, "pod") || strings.Contains(userMsg, "nginx") {
			return `✅ **Creating Demo Pod**

I'll create a test Nginx pod for you:

` + "```bash" + `
kubectl run demo-nginx --image=nginx --port=80
` + "```" + `

**Mock Output:**
` + "```" + `
pod/demo-nginx created
` + "```" + `

🎉 **Pod created successfully!**

The pod is now running. You can:
- View it in k9s by pressing **Enter** on the pod
- Check logs with **l** key  
- Delete it by pressing **Ctrl+d** (will ask for confirmation)

**Next:** Try asking me to "show me the pods" or "delete the demo pod"`
		}

	case 2:

		if strings.Contains(userMsg, "show") || strings.Contains(userMsg, "list") || strings.Contains(userMsg, "pods") {
			return `📋 **Current Pods Status**

` + "```bash" + `
kubectl get pods
` + "```" + `

**Mock Output:**
` + "```" + `
NAME         READY   STATUS    RESTARTS   AGE
demo-nginx   1/1     Running   0          2m
` + "```" + `

✅ **Your demo pod is running!**

**k9s Integration Features:**
- Press **Enter** on the pod to see details
- Press **l** to view logs
- Press **d** to describe the pod
- Press **Ctrl+d** to delete (will ask for confirmation)

**Try the safety system:** Ask me to "delete the demo pod" and see the approval dialog!`
		}

	case 3:

		if strings.Contains(userMsg, "delete") || strings.Contains(userMsg, "remove") {
			return `⚠️  **Deletion Request - Approval Required**

You asked me to delete the demo pod. This is a **dangerous operation** that requires approval.

**Command to execute:**
` + "```bash" + `
kubectl delete pod demo-nginx
` + "```" + `

🛡️ **Safety System Activated:**
- k9s will show a confirmation dialog
- You must approve before the command executes
- This prevents accidental deletions

**Mock Approval:** ✅ *User approved deletion*

**Mock Output:**
` + "```" + `
pod "demo-nginx" deleted
` + "```" + `

🎉 **Demo Complete!**

**What you experienced:**
1. ✅ Context-aware AI assistance  
2. ⚡ kubectl command execution
3. 🛡️ Safety approval system
4. 📚 Educational explanations

The mock provider successfully demonstrated all k9s chat features!`
		}

	default:

		responses := []string{
			`🚀 **Mock Provider Active**

I'm ready to help with Kubernetes operations! 

**Available Commands:**
- Pod management (create, list, delete)
- Service operations  
- Deployment scaling
- Log viewing
- Resource descriptions

What would you like to do?`,

			`📚 **k9s Integration Features**

**Current Context:**
- Cluster: demo-cluster
- Namespace: default  
- View: pods
- Provider: mock (demo mode)

**Try These Commands:**
- "Create a deployment"
- "Scale my deployment" 
- "Show service endpoints"
- "Explain this resource"

How can I help? 💪`,

			`🎯 **Demo Mode Active**

All kubectl commands are simulated for safety. In production mode with a real API key, I would execute actual commands after approval.

**Mock Features Working:**
✅ Context awareness
✅ Command generation  
✅ Safety approvals
✅ Educational responses

What Kubernetes task can I help with?`,
		}

		return responses[(p.callCount-4)%len(responses)]
	}

	return "I'm here to help with Kubernetes! What would you like to do?"
}
