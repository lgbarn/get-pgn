package common

import "bytes"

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
	Files     map[string]*MockWriteSyncCloser
	CreateErr error
	AppendErr error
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

func (m *MockFileWriter) Append(filename string) (WriteSyncCloser, error) {
	if m.AppendErr != nil {
		return nil, m.AppendErr
	}
	// Check if file exists in mock, otherwise create new
	if existing, ok := m.Files[filename]; ok {
		return existing, nil
	}
	mock := NewMockWriteSyncCloser()
	m.Files[filename] = mock
	return mock, nil
}
