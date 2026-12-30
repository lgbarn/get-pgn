package lichess

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// onePasswordTimeout gives enough time to approve a 1Password prompt.
const onePasswordTimeout = time.Minute

// ErrNoToken means that no token is configured. Lichess allows anonymous
// downloads at a lower rate, so callers can continue without a token.
var ErrNoToken = errors.New("no API token found: set LICHESS_API_TOKEN or configure 1Password CLI")

// TokenProvider defines the interface for retrieving API tokens.
type TokenProvider interface {
	GetToken() (string, error)
}

// DefaultTokenProvider tries the environment variable first, then 1Password.
type DefaultTokenProvider struct{}

// GetToken retrieves the Lichess API token.
func (p *DefaultTokenProvider) GetToken() (string, error) {
	return FetchAPIToken()
}

// FetchAPIToken retrieves the Lichess API token from the environment variable or 1Password.
// The variable has priority, so that it can replace the stored token for one command.
func FetchAPIToken() (string, error) {
	if token := strings.TrimSpace(os.Getenv("LICHESS_API_TOKEN")); token != "" {
		return token, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), onePasswordTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "op", "read", "op://Private/Lichess API/credential")
	output, err := cmd.Output()
	if err == nil {
		token := strings.TrimSpace(string(output))
		if token != "" {
			return token, nil
		}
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
