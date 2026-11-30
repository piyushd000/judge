package providers

import "sync"

// ProviderRegistry maps provider ids to adapters.
type ProviderRegistry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
	order    []string
}

var Registry *ProviderRegistry

func init() {
	Registry = &ProviderRegistry{adapters: map[string]Adapter{}}
	Register(&OpenAIAdapter{})
	Register(&AnthropicAdapter{})
	Register(&GeminiAdapter{})
	Register(&OpenRouterAdapter{})
	Register(&CustomCompatibleAdapter{})
	Register(&MockAdapter{})
}

func Register(a Adapter) {
	Registry.mu.Lock()
	defer Registry.mu.Unlock()
	if _, exists := Registry.adapters[a.ID()]; !exists {
		Registry.order = append(Registry.order, a.ID())
	}
	Registry.adapters[a.ID()] = a
}

func Get(providerID string) Adapter {
	Registry.mu.RLock()
	defer Registry.mu.RUnlock()
	return Registry.adapters[providerID]
}

func List() []Adapter {
	Registry.mu.RLock()
	defer Registry.mu.RUnlock()
	out := make([]Adapter, 0, len(Registry.order))
	for _, id := range Registry.order {
		out = append(out, Registry.adapters[id])
	}
	return out
}
