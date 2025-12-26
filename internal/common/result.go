package common

import "fmt"

// DownloadResult tracks the outcome of downloading games.
type DownloadResult struct {
	Succeeded int      // Number of successful downloads
	Failed    int      // Number of failed downloads
	Files     []string // List of created file paths
}

// HasErrors returns true if any downloads failed.
func (r *DownloadResult) HasErrors() bool {
	return r.Failed > 0
}

// Summary returns a human-readable summary of the download result.
func (r *DownloadResult) Summary() string {
	if r.Failed > 0 {
		return fmt.Sprintf("Downloaded %d archives successfully, %d failed", r.Succeeded, r.Failed)
	}
	return fmt.Sprintf("Downloaded %d archives successfully", r.Succeeded)
}
