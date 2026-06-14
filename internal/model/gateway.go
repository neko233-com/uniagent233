package model

import (
	"context"
	"fmt"
	"sync"
)

type Gateway struct {
	providers map[string]Provider
	mu        sync.RWMutex
}

func NewGateway() *Gateway {
	return &Gateway{
		providers: make(map[string]Provider),
	}
}

func (g *Gateway) RegisterProvider(provider Provider) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.providers[provider.Name()] = provider
}

func (g *Gateway) Complete(ctx context.Context, providerName string, req CompletionRequest) (*CompletionResponse, error) {
	g.mu.RLock()
	provider, ok := g.providers[providerName]
	g.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}

	return provider.Complete(ctx, req)
}

func (g *Gateway) ListProviders() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	providers := make([]string, 0, len(g.providers))
	for name := range g.providers {
		providers = append(providers, name)
	}

	return providers
}
