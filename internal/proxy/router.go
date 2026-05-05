package proxy

import (
	"github.com/dipsubhro/llm-gateway/internal/provider"
)

type Router struct {
	providers map[string]provider.Provider
}

func NewRouter(providers map[string]provider.Provider) *Router {
	return &Router{providers: providers}
}
