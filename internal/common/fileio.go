package common

import (
	"io"
	"os"
)

// WriteSyncCloser combines Writer, Syncer, and Closer interfaces.
type WriteSyncCloser interface {
	io.Writer
	io.Closer
	Sync() error
}

// FileWriter defines the interface for file writing operations.
type FileWriter interface {
	// Create creates a new file for writing, truncating if it exists.
	Create(filename string) (WriteSyncCloser, error)
	// Append opens a file for appending, creating if it doesn't exist.
	Append(filename string) (WriteSyncCloser, error)
}

// OSFileWriter implements FileWriter using the OS filesystem.
type OSFileWriter struct{}

// Create creates a new file with secure permissions (0600).
func (f *OSFileWriter) Create(filename string) (WriteSyncCloser, error) {
	return os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}

// Append opens a file for appending with secure permissions (0600).
func (f *OSFileWriter) Append(filename string) (WriteSyncCloser, error) {
	return os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
}
