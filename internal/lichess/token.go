package lichess

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// ErrNoToken means that no token is configured. Lichess allows anonymous
// downloads at a lower rate, so callers can continue without a token.
var ErrNoToken = errors.New("no API token found: set LICHESS_API_TOKEN or configure 1Password CLI")

// TokenProvider defines the interface for retrieving API tokens.
type TokenProvider interface {
	GetToken() (string, error)
}

// DefaultTokenProvider tries 1Password first, then environment variable.
type DefaultTokenProvider struct{}

// GetToken retrieves the Lichess API token.
func (p *DefaultTokenProvider) GetToken() (string, error) {
	return FetchAPIToken()
}

// FetchAPIToken retrieves the Lichess API token from 1Password or environment variable.
func FetchAPIToken() (string, error) {
	// Try 1Password first
	cmd := exec.Command("op", "read", "op://Private/Lichess API/credential")
	output, err := cmd.Output()
	if err == nil {
		token := strings.TrimSpace(string(output))
		if token != "" {
			return token, nil
		}
	}

	// Fall back to environment variable
	token := os.Getenv("LICHESS_API_TOKEN")
	if token != "" {
		return strings.TrimSpace(token), nil
	}

	return "", ErrNoToken
}

// CachingTokenProvider wraps a token fetch function with caching.
type CachingTokenProvider struct {
	fetchFunc func() (string, error)
	token     string
	once      sync.Once
	err       error
}

// NewCachingTokenProvider creates a new caching token provider.
func NewCachingTokenProvider(fetchFunc func() (string, error)) *CachingTokenProvider {
	return &CachingTokenProvider{
		fetchFunc: fetchFunc,
	}
}

// GetToken returns the cached token or fetches it if not cached.
func (p *CachingTokenProvider) GetToken() (string, error) {
	p.once.Do(func() {
		p.token, p.err = p.fetchFunc()
	})
	return p.token, p.err
}

// Global cached token provider for CLI usage
var globalTokenProvider = NewCachingTokenProvider(FetchAPIToken)

// GetAPIToken retrieves the Lichess API token, caching the result.
func GetAPIToken() (string, error) {
	return globalTokenProvider.GetToken()
}
