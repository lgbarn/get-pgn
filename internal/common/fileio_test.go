package common

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOSFileWriter_Create(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test.txt")

	fw := &OSFileWriter{}
	f, err := fw.Create(filename)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	defer f.Close()

	content := []byte("hello world")
	n, err := f.Write(content)
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if n != len(content) {
		t.Errorf("Write() n = %d, want %d", n, len(content))
	}

	if err := f.Sync(); err != nil {
		t.Errorf("Sync() error = %v", err)
	}
	if err := f.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}

	// Verify file contents
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("file content = %q, want %q", string(data), "hello world")
	}

	// Verify permissions
	info, err := os.Stat(filename)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	// On Unix, check that permissions are 0600
	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("file permissions = %o, want %o", perm, 0600)
	}
}

func TestOSFileWriter_Replace(t *testing.T) {
	dir := t.TempDir()
	filename := filepath.Join(dir, "games.pgn")
	if err := os.WriteFile(filename, []byte("old content"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := (&OSFileWriter{}).Replace(filename, []byte("new")); err != nil {
		t.Fatalf("Replace() error = %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new" {
		t.Errorf("file content = %q, want %q", data, "new")
	}
	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("file permissions = %o, want 600", perm)
	}
}

func TestOSFileWriter_Replace_RemovesTempFileOnError(t *testing.T) {
	dir := t.TempDir()
	// A rename onto a directory fails after the temporary file is written.
	target := filepath.Join(dir, "games.pgn")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}

	err := (&OSFileWriter{}).Replace(target, []byte("new"))

	var linkErr *os.LinkError
	if !errors.As(err, &linkErr) {
		t.Fatalf("Replace() error = %v, want a rename error", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "games.pgn" {
		t.Errorf("directory entries = %v, want only games.pgn", entries)
	}
}

func TestMockFileWriter(t *testing.T) {
	mock := NewMockFileWriter()

	f, err := mock.Create("test.txt")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	f.Write([]byte("test content"))
	f.Sync()
	f.Close()

	// Verify mock tracked the file
	if _, ok := mock.Files["test.txt"]; !ok {
		t.Error("mock did not track file")
	}

	// Verify content
	content := mock.Files["test.txt"].Buffer.String()
	if content != "test content" {
		t.Errorf("content = %q, want %q", content, "test content")
	}

	// Verify sync/close called
	if !mock.Files["test.txt"].Synced() {
		t.Error("Sync was not called")
	}
	if !mock.Files["test.txt"].Closed() {
		t.Error("Close was not called")
	}
}
