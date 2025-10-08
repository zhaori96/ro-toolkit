package grf

import (
	"os"
	"path/filepath"
	"testing"
)

// TestWriter_AddFile tests adding files from filesystem
func TestWriter_AddFile(t *testing.T) {
	writer := NewWriter(Version0x200)

	// Create a temporary file
	tmpfile, err := os.CreateTemp("", "test*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	content := []byte("Hello from file!")
	if _, err := tmpfile.Write(content); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	// Add file to GRF
	err = writer.AddFile("test.txt", tmpfile.Name())
	if err != nil {
		t.Errorf("AddFile() failed: %v", err)
	}

	// Verify file was added
	if len(writer.entries) != 1 {
		t.Errorf("Expected 1 file, got %d", len(writer.entries))
	}

	// Test adding non-existent file
	err = writer.AddFile("nonexistent.txt", "/nonexistent/file.txt")
	if err == nil {
		t.Error("Expected error when adding non-existent file")
	}
}

// TestWriter_AddDirectory tests adding a directory recursively
func TestWriter_AddDirectory(t *testing.T) {
	writer := NewWriter(Version0x200)

	// Create temporary directory structure
	tmpdir := t.TempDir()

	// Create test files
	files := map[string]string{
		"file1.txt":         "content1",
		"subdir/file2.txt":  "content2",
		"subdir/file3.txt":  "content3",
		"subdir2/file4.txt": "content4",
	}

	for path, content := range files {
		fullPath := filepath.Join(tmpdir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Add directory to GRF
	err := writer.AddDirectory(tmpdir, "data")
	if err != nil {
		t.Errorf("AddDirectory() failed: %v", err)
	}

	// Verify all files were added
	if len(writer.entries) != 4 {
		t.Errorf("Expected 4 files, got %d", len(writer.entries))
	}

	// Verify prefix was applied
	if _, ok := writer.entries["data\\file1.txt"]; !ok {
		t.Error("Expected file with 'data\\' prefix")
	}

	// Test with empty prefix
	writer2 := NewWriter(Version0x200)
	err = writer2.AddDirectory(tmpdir, "")
	if err != nil {
		t.Errorf("AddDirectory() with empty prefix failed: %v", err)
	}

	if len(writer2.entries) != 4 {
		t.Errorf("Expected 4 files, got %d", len(writer2.entries))
	}
}

// TestWriter_Save tests saving to a file
func TestWriter_Save(t *testing.T) {
	writer := NewWriter(Version0x200)

	// Add test data
	err := writer.Add("test.txt", []byte("Hello, GRF!"))
	if err != nil {
		t.Fatal(err)
	}

	// Save to file
	tmpfile := filepath.Join(t.TempDir(), "test.grf")
	err = writer.Save(tmpfile)
	if err != nil {
		t.Errorf("Save() failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(tmpfile); os.IsNotExist(err) {
		t.Error("Save() did not create file")
	}

	// Verify file can be opened
	archive, err := Open(tmpfile)
	if err != nil {
		t.Errorf("Failed to open saved GRF: %v", err)
	}
	defer archive.Close()

	// Verify content
	data, err := archive.Extract("test.txt")
	if err != nil {
		t.Errorf("Failed to extract from saved GRF: %v", err)
	}

	if string(data) != "Hello, GRF!" {
		t.Errorf("Expected 'Hello, GRF!', got %q", string(data))
	}
}

// TestWriter_SaveInvalidPath tests saving to invalid path
func TestWriter_SaveInvalidPath(t *testing.T) {
	writer := NewWriter(Version0x200)
	writer.Add("test.txt", []byte("test"))

	// Try to save to invalid path
	err := writer.Save("/nonexistent/directory/test.grf")
	if err == nil {
		t.Error("Expected error when saving to invalid path")
	}
}

// TestWriter_NewWriter tests NewWriter with different versions
func TestWriter_NewWriter(t *testing.T) {
	tests := []struct {
		name    string
		version Version
	}{
		{"version 0x102", Version0x102},
		{"version 0x103", Version0x103},
		{"version 0x200", Version0x200},
		{"version 0x300", Version0x300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := NewWriter(tt.version)
			if writer == nil {
				t.Error("NewWriter() returned nil")
			}
			if writer.version != tt.version {
				t.Errorf("Expected version 0x%04X, got 0x%04X", tt.version, writer.version)
			}
		})
	}

	// Test default version
	writer := NewWriter(0)
	if writer.version != Version0x200 {
		t.Errorf("Expected default version 0x0200, got 0x%04X", writer.version)
	}
}
