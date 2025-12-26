package chesscom

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/lgbarn/get-pgn/internal/common"
)

// Client provides access to the Chess.com API.
type Client struct {
	httpClient common.HTTPClient
	userAgent  string
}

// NewClient creates a new Chess.com API client.
func NewClient(httpClient common.HTTPClient) *Client {
	return &Client{
		httpClient: httpClient,
		userAgent:  common.ChessComUserAgent,
	}
}

// GetArchives fetches the list of game archives for a player.
// Chess.com archives endpoint: https://api.chess.com/pub/player/{username}/games/archives
func (c *Client) GetArchives(player string) (*MonthlyArchives, error) {
	apiURL := fmt.Sprintf("https://api.chess.com/pub/player/%s/games/archives", url.PathEscape(player))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)

	response, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("rate limited (429) - wait and retry")
	}
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("player '%s' not found", player)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	archives := &MonthlyArchives{}
	if err := archives.Parse(data); err != nil {
		return nil, fmt.Errorf("parsing archives: %w", err)
	}

	return archives, nil
}
