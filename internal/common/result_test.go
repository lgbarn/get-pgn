package common

import "testing"

func TestDownloadResult_HasErrors(t *testing.T) {
	tests := []struct {
		name   string
		result DownloadResult
		want   bool
	}{
		{"no errors", DownloadResult{Succeeded: 5, Failed: 0}, false},
		{"has errors", DownloadResult{Succeeded: 3, Failed: 2}, true},
		{"all failed", DownloadResult{Succeeded: 0, Failed: 5}, true},
		{"empty result", DownloadResult{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.HasErrors(); got != tt.want {
				t.Errorf("HasErrors() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDownloadResult_Summary(t *testing.T) {
	tests := []struct {
		name   string
		result DownloadResult
		want   string
	}{
		{
			"success only",
			DownloadResult{Succeeded: 5, Failed: 0},
			"Downloaded 5 archives successfully",
		},
		{
			"with failures",
			DownloadResult{Succeeded: 3, Failed: 2},
			"Downloaded 3 archives successfully, 2 failed",
		},
		{
			"single success",
			DownloadResult{Succeeded: 1, Failed: 0},
			"Downloaded 1 archives successfully",
		},
		{
			"all failed",
			DownloadResult{Succeeded: 0, Failed: 5},
			"Downloaded 0 archives successfully, 5 failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.Summary(); got != tt.want {
				t.Errorf("Summary() = %q, want %q", got, tt.want)
			}
		})
	}
}
