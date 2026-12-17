// Purpose: Compose the selected typed API request without performing HTTP I/O.
// Pattern: Provider request adapter.
// Usage: Full encoding and replayable headers share the same dialect constructors.
// Related: internal/provider/protocol/chat/request.go, internal/provider/protocol/ollama/request.go, internal/provider/protocol/responses/request.go.
package protocol

import (
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	modelconn "github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/provider/protocol/chat"
	"github.com/keonho-kim/meca/internal/provider/protocol/native"
	"github.com/keonho-kim/meca/internal/provider/protocol/ollama"
	"github.com/keonho-kim/meca/internal/provider/protocol/responses"
)

func Encode(kind modelconn.ProviderKind, baseURL string, info *modelconn.ModelInfo, request modelapi.Request, messages []Message, controls Controls) (string, []byte, error) {
	var uncached *Encoder
	if kind == modelconn.Claude {
		endpoint, body, _, err := uncached.claudeRequest(baseURL, request, messages, controls)
		return endpoint, body, err
	}
	if kind == modelconn.Gemini {
		return uncached.geminiRequest(baseURL, request, messages, controls)
	}
	if modelconn.UsesResponses(kind) {
		input, err := responseInput(messages)
		if err != nil {
			return "", nil, err
		}
		body := responseHeader(kind, request, controls)
		body.Input = &input
		content, err := wireJSON.Marshal(body)
		return baseURL + "/responses", content, err
	}
	if kind == modelconn.Ollama {
		body := ollamaPayload(info, request, controls)
		body.Messages = &messages
		content, err := wireJSON.Marshal(body)
		return baseURL + "/chat", content, err
	}
	endpoint, body := chatPayload(kind, baseURL, request, controls)
	body.Messages = &messages
	content, err := wireJSON.Marshal(body)
	return endpoint, content, err
}

// Use required selection only for known dialects. The engine also checks the response.
func toolPolicy(kind modelconn.ProviderKind, required bool) (string, *bool) {
	if required && (kind == modelconn.OpenAI || kind == modelconn.OpenRouter) {
		return "required", new(false)
	}
	return "auto", new(true)
}

func chatPayload(kind modelconn.ProviderKind, baseURL string, request modelapi.Request, controls Controls) (string, chat.Request[Message]) {
	body := chat.Request[Message]{Model: request.ModelID, Stream: true, Think: controls.Think, ChatTemplate: controls.Template, ReasoningEffort: controls.ReasoningEffort, Reasoning: controls.Reasoning, MaxTokens: request.MaxOutput, Temperature: request.Temperature, Tools: native.Tools(request.Tools)}
	if len(body.Tools) > 0 {
		body.ToolChoice, body.ParallelCalls = toolPolicy(kind, request.RequireTool)
	}
	body.StreamOptions = &chat.StreamOptions{IncludeUsage: true, ContinuousUsage: kind == modelconn.VLLM || kind == modelconn.SGLang}
	return baseURL + "/chat/completions", body
}
func ollamaPayload(info *modelconn.ModelInfo, request modelapi.Request, controls Controls) ollama.Request[Message] {
	body := ollama.Request[Message]{Model: request.ModelID, Stream: true, Think: controls.Think, ChatTemplate: controls.Template, ReasoningEffort: controls.ReasoningEffort, Tools: native.Tools(request.Tools), Options: &ollama.Options{NumPredict: request.MaxOutput, Temperature: request.Temperature}}
	if info != nil {
		body.Options.NumCtx = info.ContextWindow
	}
	if controls.Reasoning != nil {
		body.Reasoning = controls.Reasoning
	}
	return body
}

func responseHeader(kind modelconn.ProviderKind, request modelapi.Request, controls Controls) responses.Request {
	temperature := request.Temperature
	if kind == modelconn.OpenAI {
		temperature = nil
	}
	body := responses.Header(request.ModelID, request.MaxOutput, controls.ReasoningEffort, temperature, request.Tools)
	if kind == modelconn.OpenAI {
		if len(body.Tools) > 0 {
			body.ToolChoice, body.Parallel = toolPolicy(kind, request.RequireTool)
		}
		if !controls.OmitThinkingSummary {
			if body.Reasoning == nil {
				body.Reasoning = map[string]string{}
			}
			body.Reasoning["summary"] = "auto"
		}
		for _, tool := range body.Tools {
			tool["strict"] = false
		}
	}
	return body
}
