package common

import (
	"io"
	"os"
	"path/filepath"
	"time"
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
	// Replace writes data to filename in one step. If it returns an error,
	// an existing file keeps its old content.
	Replace(filename string, data []byte) error
	// ReadFile returns the content of filename. If the file does not exist,
	// the error is fs.ErrNotExist.
	ReadFile(filename string) ([]byte, error)
	// ModTime returns the time of the last change to filename. If the file
	// does not exist, the error is fs.ErrNotExist.
	ModTime(filename string) (time.Time, error)
}

// OSFileWriter implements FileWriter using the OS filesystem.
type OSFileWriter struct{}

// Create creates a new file with secure permissions (0600).
func (f *OSFileWriter) Create(filename string) (WriteSyncCloser, error) {
	return os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}

// ReadFile returns the content of filename.
func (f *OSFileWriter) ReadFile(filename string) ([]byte, error) {
	return os.ReadFile(filename)
}

// ModTime returns the time of the last change to filename.
func (f *OSFileWriter) ModTime(filename string) (time.Time, error) {
	info, err := os.Stat(filename)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

// Replace writes data to a temporary file in the same directory, then renames
// it to filename. The file has secure permissions (0600).
func (f *OSFileWriter) Replace(filename string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(filename), filepath.Base(filename)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // has no effect after a successful rename

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filename)
}
