package secrets

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// SecretResult holds the resolved secret attributes.
type SecretResult struct {
	Username string
	Password string
	Raw      map[string]any
}

// SecretProvider defines the interface for fetching secret credentials from various sources.
type SecretProvider interface {
	// Scheme returns the URI scheme this provider handles (e.g. "file", "env").
	Scheme() string
	// GetSecret resolves credentials from a reference URI or identifier.
	GetSecret(ctx context.Context, ref string) (SecretResult, error)
}

// Manager coordinates secret providers and resolves references.
type Manager struct {
	mu        sync.RWMutex
	providers map[string]SecretProvider
}

// NewManager creates a Manager with the given providers registered.
func NewManager(providers ...SecretProvider) *Manager {
	m := &Manager{
		providers: make(map[string]SecretProvider),
	}
	for _, p := range providers {
		m.Register(p)
	}
	return m
}

// DefaultManager creates a Manager configured with built-in zero-dependency providers (File and Env).
func DefaultManager() *Manager {
	return NewManager(
		NewFileProvider(),
		NewEnvProvider(),
	)
}

// Register registers a provider for its scheme. Registration is case-insensitive.
func (m *Manager) Register(p SecretProvider) {
	if p == nil {
		return
	}
	scheme := strings.ToLower(strings.TrimSpace(p.Scheme()))
	if scheme == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.providers[scheme] = p
}

// DetectScheme extracts the scheme from a reference string.
// If ref contains a "scheme://" prefix (e.g. "file:///path", "env://VAR"),
// it returns the lowercased scheme and the remaining target.
// Otherwise, it returns an empty scheme and the original ref.
func DetectScheme(ref string) (scheme, target string) {
	ref = strings.TrimSpace(ref)
	if before, after, ok := strings.Cut(ref, "://"); ok {
		if !strings.ContainsAny(before, "/\\ \t\r\n") && before != "" {
			return strings.ToLower(before), after
		}
	}
	return "", ref
}

// Resolve parses the ref URI and delegates to the appropriate SecretProvider.
// If no scheme is specified (no "://"), it defaults to the "file" provider.
func (m *Manager) Resolve(ctx context.Context, ref string) (SecretResult, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return SecretResult{}, fmt.Errorf("empty secret reference")
	}

	scheme, _ := DetectScheme(ref)
	if scheme == "" {
		scheme = "file"
	}

	m.mu.RLock()
	provider, ok := m.providers[scheme]
	m.mu.RUnlock()

	if !ok {
		return SecretResult{}, fmt.Errorf("unsupported secret provider scheme %q for ref: %s", scheme, ref)
	}

	return provider.GetSecret(ctx, ref)
}
