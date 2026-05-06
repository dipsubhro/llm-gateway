package proxy

import (
	"fmt"
	"strings"

	"github.com/dipsubhro/llm-gateway/internal/provider"
)

type Router struct {
	providers map[string]provider.Provider
}

func NewRouter(providers map[string]provider.Provider) *Router {
	return &Router{providers: providers}
}

// Routes based on model name prefix
func (r *Router) Route(model string) (provider.Provider, error) {
	model = strings.ToLower(model)

	switch {
	case strings.HasPrefix(model, "gpt-"):
		return r.get("openai")

	case strings.HasPrefix(model, "claude-"):
		return r.get("anthropic")

	case strings.HasPrefix(model, "gemini-"):
		return r.get("gemini")

	default:
		return nil, fmt.Errorf("router: unknown model %q — use gpt-*, claude-*, or gemini-*", model)
	}
}

func (r *Router) get(name string) (provider.Provider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("router: provider %q not configured", name)
	}
	return p, nil
}
