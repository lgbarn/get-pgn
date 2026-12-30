package common

import (
	"bytes"
	"io/fs"
	"time"
)

// MockWriteSyncCloser implements WriteSyncCloser for testing.
type MockWriteSyncCloser struct {
	Buffer   *bytes.Buffer
	closed   bool
	synced   bool
	CloseErr error
	SyncErr  error
	WriteErr error
}

// NewMockWriteSyncCloser creates a new mock writer.
func NewMockWriteSyncCloser() *MockWriteSyncCloser {
	return &MockWriteSyncCloser{
		Buffer: new(bytes.Buffer),
	}
}

func (m *MockWriteSyncCloser) Write(p []byte) (int, error) {
	if m.WriteErr != nil {
		return 0, m.WriteErr
	}
	return m.Buffer.Write(p)
}

func (m *MockWriteSyncCloser) Close() error {
	m.closed = true
	return m.CloseErr
}

func (m *MockWriteSyncCloser) Sync() error {
	m.synced = true
	return m.SyncErr
}

// Closed returns whether Close was called.
func (m *MockWriteSyncCloser) Closed() bool {
	return m.closed
}

// Synced returns whether Sync was called.
func (m *MockWriteSyncCloser) Synced() bool {
	return m.synced
}

// MockFileWriter implements FileWriter for testing.
type MockFileWriter struct {
	Files      map[string]*MockWriteSyncCloser
	CreateErr  error
	ReplaceErr error
	ModTimes   map[string]time.Time // zero time if a file is not listed
}

// NewMockFileWriter creates a new mock file writer.
func NewMockFileWriter() *MockFileWriter {
	return &MockFileWriter{
		Files: make(map[string]*MockWriteSyncCloser),
	}
}

func (m *MockFileWriter) Create(filename string) (WriteSyncCloser, error) {
	if m.CreateErr != nil {
		return nil, m.CreateErr
	}
	mock := NewMockWriteSyncCloser()
	m.Files[filename] = mock
	return mock, nil
}

// Replace stores data as the content of filename.
func (m *MockFileWriter) Replace(filename string, data []byte) error {
	if m.ReplaceErr != nil {
		return m.ReplaceErr
	}
	mock := NewMockWriteSyncCloser()
	mock.Buffer.Write(data)
	m.Files[filename] = mock
	return nil
}

// ReadFile returns the content of filename.
func (m *MockFileWriter) ReadFile(filename string) ([]byte, error) {
	f, ok := m.Files[filename]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return bytes.Clone(f.Buffer.Bytes()), nil
}

// ModTime returns the time from ModTimes.
func (m *MockFileWriter) ModTime(filename string) (time.Time, error) {
	if _, ok := m.Files[filename]; !ok {
		return time.Time{}, fs.ErrNotExist
	}
	return m.ModTimes[filename], nil
}
