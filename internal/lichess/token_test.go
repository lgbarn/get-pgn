package lichess

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// MockTokenProvider implements TokenProvider for testing.
type MockTokenProvider struct {
	Token string
	Err   error
}

func (m *MockTokenProvider) GetToken() (string, error) {
	return m.Token, m.Err
}

func TestFetchAPIToken_EnvVar(t *testing.T) {
	// Save and restore original env var
	original := os.Getenv("LICHESS_API_TOKEN")
	defer os.Setenv("LICHESS_API_TOKEN", original)

	tests := []struct {
		name    string
		envVar  string
		wantErr bool
	}{
		{"valid token", "test-token", false},
		{"token with whitespace", "  token-with-spaces  ", false},
		// Note: We can't test 1Password without it being installed,
		// and we can't test missing token without clearing both sources
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("LICHESS_API_TOKEN", tt.envVar)

			token, err := FetchAPIToken()
			if (err != nil) != tt.wantErr {
				t.Errorf("FetchAPIToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token != "test-token" && token != "token-with-spaces" {
				t.Errorf("FetchAPIToken() = %q, want trimmed token", token)
			}
		})
	}
}

func TestFetchAPIToken_Missing(t *testing.T) {
	t.Setenv("LICHESS_API_TOKEN", "")
	t.Setenv("PATH", "") // hide the 1Password CLI

	_, err := FetchAPIToken()
	if !errors.Is(err, ErrNoToken) {
		t.Errorf("FetchAPIToken() error = %v, want ErrNoToken", err)
	}
}

func TestCachingTokenProvider(t *testing.T) {
	callCount := 0
	fetchFunc := func() (string, error) {
		callCount++
		return "cached-token", nil
	}

	provider := NewCachingTokenProvider(fetchFunc)

	// First call
	token1, err := provider.GetToken()
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}
	if token1 != "cached-token" {
		t.Errorf("token1 = %q, want 'cached-token'", token1)
	}

	// Second call should use cache
	token2, err := provider.GetToken()
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}
	if token2 != "cached-token" {
		t.Errorf("token2 = %q, want 'cached-token'", token2)
	}

	// Verify fetch was only called once
	if callCount != 1 {
		t.Errorf("fetchFunc called %d times, want 1", callCount)
	}
}

func TestCachingTokenProvider_Error(t *testing.T) {
	expectedErr := fmt.Errorf("token fetch error")
	callCount := 0
	fetchFunc := func() (string, error) {
		callCount++
		return "", expectedErr
	}

	provider := NewCachingTokenProvider(fetchFunc)

	// First call - should get error
	_, err := provider.GetToken()
	if err != expectedErr {
		t.Errorf("GetToken() error = %v, want %v", err, expectedErr)
	}

	// Second call - should get same cached error
	_, err = provider.GetToken()
	if err != expectedErr {
		t.Errorf("GetToken() error = %v, want %v", err, expectedErr)
	}

	// Verify fetch was only called once (error is cached too)
	if callCount != 1 {
		t.Errorf("fetchFunc called %d times, want 1", callCount)
	}
}

func TestMockTokenProvider(t *testing.T) {
	mock := &MockTokenProvider{Token: "mock-token"}

	token, err := mock.GetToken()
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}
	if token != "mock-token" {
		t.Errorf("token = %q, want 'mock-token'", token)
	}

	// Test with error
	mockErr := &MockTokenProvider{Err: fmt.Errorf("mock error")}
	_, err = mockErr.GetToken()
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestFetchAPIToken_EnvVarHasPriority(t *testing.T) {
	dir := t.TempDir()
	op := "#!/bin/sh\necho token-from-1password\n"
	if err := os.WriteFile(filepath.Join(dir, "op"), []byte(op), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	for env, want := range map[string]string{"": "token-from-1password", "token-from-env": "token-from-env"} {
		t.Setenv("LICHESS_API_TOKEN", env)
		if got, err := FetchAPIToken(); err != nil || got != want {
			t.Errorf("with LICHESS_API_TOKEN=%q: FetchAPIToken() = %q, %v, want %q", env, got, err, want)
		}
	}
}
