// Purpose: Normalize provider API roots without changing stored connection identities.
// Pattern: Simple Module.
// Usage: Provider discovery and generation use Connection.APIBase.
// Related: internal/provider/discovery/client.go, internal/provider/httpclient/request.go.
package connection

import "strings"

func (c Connection) APIBase() string {
	base := c.Endpoint
	if c.Kind == Gemini {
		return strings.TrimSuffix(base, "/v1beta") + "/v1beta"
	}
	if c.Kind == OpenRouter {
		base = strings.TrimSuffix(base, "/v1")
		return strings.TrimSuffix(base, "/api") + "/api/v1"
	}
	if c.Kind == LMStudio {
		base = strings.TrimSuffix(base, "/api/v1")
	}
	if c.Kind == Ollama {
		return strings.TrimSuffix(base, "/api") + "/api"
	}
	return strings.TrimSuffix(base, "/v1") + "/v1"
}

func UsesResponses(kind ProviderKind) bool { return kind == LMStudio || kind == OpenAI }

// OpenRouter routing shortcuts affect requests, but are absent from the model catalog.
const (
	Nitro = ":nitro"
	Floor = ":floor"
)

func SplitOpenRouterModel(id string) (base, route string) {
	for _, suffix := range []string{Nitro, Floor} {
		if name, ok := strings.CutSuffix(id, suffix); ok {
			return name, suffix
		}
	}
	return id, ""
}
