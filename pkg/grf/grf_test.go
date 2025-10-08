package grf

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestOpen tests opening a GRF archive
func TestOpen(t *testing.T) {
	// Create a minimal test GRF
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	// Test opening the GRF
	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Verify basic properties
	if archive == nil {
		t.Fatal("Open() returned nil archive")
	}

	if archive.Version() != Version0x200 {
		t.Errorf("Expected version 0x0200, got 0x%04X", archive.Version())
	}
}

// TestOpenInvalidFile tests opening an invalid file
func TestOpenInvalidFile(t *testing.T) {
	_, err := Open("nonexistent.grf")
	if err == nil {
		t.Error("Expected error when opening nonexistent file")
	}
}

// TestOpenInvalidGRF tests opening a file that isn't a GRF
func TestOpenInvalidGRF(t *testing.T) {
	// Create a temporary file with invalid content
	tmpfile, err := os.CreateTemp("", "invalid*.grf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.WriteString("This is not a GRF file")
	tmpfile.Close()

	_, err = Open(tmpfile.Name())
	if err == nil {
		t.Error("Expected error when opening invalid GRF file")
	}
}

// TestList tests listing files in a GRF
func TestList(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	entries := archive.List()
	if len(entries) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(entries))
	}
}

// TestGet tests retrieving a file entry
func TestGet(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test getting an existing file
	entry := archive.Get("test.txt")
	if entry == nil {
		t.Error("Get() returned nil for existing file")
	}

	// Test getting a non-existent file
	entry = archive.Get("nonexistent.txt")
	if entry != nil {
		t.Error("Get() should return nil for non-existent file")
	}
}

// TestExtract tests extracting a file
func TestExtract(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test extracting an existing file
	data, err := archive.Extract("test.txt")
	if err != nil {
		t.Errorf("Extract() failed: %v", err)
	}

	expected := "Hello, GRF!"
	if string(data) != expected {
		t.Errorf("Expected %q, got %q", expected, string(data))
	}

	// Test extracting a non-existent file
	_, err = archive.Extract("nonexistent.txt")
	if err == nil {
		t.Error("Expected error when extracting non-existent file")
	}
}

// TestExtractTo tests extracting a file to a writer
func TestExtractTo(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test extracting to a buffer
	var buf bytes.Buffer
	err = archive.ExtractTo("test.txt", &buf)
	if err != nil {
		t.Errorf("ExtractTo() failed: %v", err)
	}

	expected := "Hello, GRF!"
	if buf.String() != expected {
		t.Errorf("Expected %q, got %q", expected, buf.String())
	}
}

// TestFileCount tests the FileCount method
func TestFileCount(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	count := archive.FileCount()
	if count != 2 {
		t.Errorf("Expected 2 files, got %d", count)
	}
}

// TestEntry tests Entry methods
func TestEntry(t *testing.T) {
	entry := &Entry{
		Name:             "test.txt",
		SizeCompressed:   30,
		SizeDecompressed: 100,
		Flags:            FlagFile,
	}

	// Test IsFile
	if !entry.IsFile() {
		t.Error("IsFile() should return true for file entry")
	}

	// Test IsEncrypted
	if entry.IsEncrypted() {
		t.Error("IsEncrypted() should return false for unencrypted entry")
	}

	// Test CompressionRatio
	ratio := entry.CompressionRatio()
	expected := 30.0
	if ratio != expected {
		t.Errorf("Expected compression ratio %f, got %f", expected, ratio)
	}

	// Test encrypted entry
	encryptedEntry := &Entry{
		Name:  "encrypted.txt",
		Flags: FlagFileEncrypted,
	}
	if !encryptedEntry.IsEncrypted() {
		t.Error("IsEncrypted() should return true for encrypted entry")
	}

	// Test empty file compression ratio
	emptyEntry := &Entry{
		SizeCompressed:   0,
		SizeDecompressed: 0,
	}
	if emptyEntry.CompressionRatio() != 0 {
		t.Error("CompressionRatio() should return 0 for empty file")
	}
}

// TestHeader tests Header methods
func TestHeader(t *testing.T) {
	// Test valid header
	validHeader := Header{
		Magic:   [16]byte{'M', 'a', 's', 't', 'e', 'r', ' ', 'o', 'f', ' ', 'M', 'a', 'g', 'i', 'c', 0},
		Version: Version0x200,
	}

	if !validHeader.IsValid() {
		t.Error("IsValid() should return true for valid header")
	}

	if !validHeader.IsSupportedVersion() {
		t.Error("IsSupportedVersion() should return true for version 0x200")
	}

	// Test invalid header
	invalidHeader := Header{
		Magic: [16]byte{'I', 'N', 'V', 'A', 'L', 'I', 'D'},
	}

	if invalidHeader.IsValid() {
		t.Error("IsValid() should return false for invalid header")
	}

	// Test unsupported version
	unsupportedHeader := Header{
		Magic:   validHeader.Magic,
		Version: 0x9999,
	}

	if unsupportedHeader.IsSupportedVersion() {
		t.Error("IsSupportedVersion() should return false for unsupported version")
	}

	// Test all supported versions
	supportedVersions := []Version{Version0x102, Version0x103, Version0x200, Version0x300}
	for _, v := range supportedVersions {
		h := Header{
			Magic:   validHeader.Magic,
			Version: v,
		}
		if !h.IsSupportedVersion() {
			t.Errorf("IsSupportedVersion() should return true for version 0x%04X", v)
		}
	}
}

// TestFind tests the Find method with pattern matching
func TestFind(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	tests := []struct {
		name     string
		pattern  string
		expected int
	}{
		{"all txt files", "*.txt", 2},
		{"specific file", "test.txt", 1},
		{"no matches", "*.spr", 0},
		{"wildcard middle", "t?st.txt", 1},
		{"wildcard start", "*data*", 1},
		{"case insensitive", "TEST.TXT", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := archive.Find(tt.pattern)
			if len(results) != tt.expected {
				t.Errorf("Find(%q) returned %d results, expected %d",
					tt.pattern, len(results), tt.expected)
			}
		})
	}
}

// TestGetInfo tests the GetInfo method
func TestGetInfo(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	info := archive.GetInfo()

	// Check basic counts
	if info.FileCount != 2 {
		t.Errorf("Expected FileCount 2, got %d", info.FileCount)
	}

	if info.Version != Version0x200 {
		t.Errorf("Expected version 0x0200, got 0x%04X", info.Version)
	}

	// Check that sizes are non-zero
	if info.TotalSizeCompressed <= 0 {
		t.Error("TotalSizeCompressed should be > 0")
	}

	if info.TotalSizeUncompressed <= 0 {
		t.Error("TotalSizeUncompressed should be > 0")
	}

	// Check that compression ratio is calculated
	// Note: Small files may have ratio > 100% due to compression overhead
	if info.AverageCompressionRatio < 0 {
		t.Errorf("AverageCompressionRatio should be >= 0, got %.2f", info.AverageCompressionRatio)
	}

	// Check encrypted files count (our test GRF has no encrypted files)
	if info.EncryptedFiles != 0 {
		t.Errorf("Expected 0 encrypted files, got %d", info.EncryptedFiles)
	}
}

// TestVersionMethod tests the Version method
func TestVersionMethod(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	version := archive.Version()
	if version != Version0x200 {
		t.Errorf("Expected version 0x0200, got 0x%04X", version)
	}
}

// TestClose tests closing an archive
func TestClose(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}

	// Test closing
	err = archive.Close()
	if err != nil {
		t.Errorf("Close() failed: %v", err)
	}

	// Note: Calling Close() again will error with "file already closed"
	// This is expected behavior from os.File.Close()
}

// TestExtractMultiple tests extracting multiple files at once
func TestExtractMultiple(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test extracting multiple existing files
	files := []string{"test.txt", "data.txt"}
	results, errors := archive.ExtractMultiple(files)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Verify content
	if string(results["test.txt"]) != "Hello, GRF!" {
		t.Errorf("Unexpected content for test.txt")
	}

	if string(results["data.txt"]) != "Test data content" {
		t.Errorf("Unexpected content for data.txt")
	}

	// Test with non-existent file
	files = []string{"test.txt", "nonexistent.txt"}
	results, errors = archive.ExtractMultiple(files)

	if len(errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(errors))
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if _, ok := errors["nonexistent.txt"]; !ok {
		t.Error("Expected error for nonexistent.txt")
	}
}

// TestExtractMultipleWithProgress tests progress callback functionality
func TestExtractMultipleWithProgress(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test progress callback
	files := []string{"test.txt", "data.txt"}
	callCount := 0
	expectedCalls := 2

	callback := func(current, total int) bool {
		callCount++
		if current > total {
			t.Errorf("Current (%d) should not exceed total (%d)", current, total)
		}
		if total != expectedCalls {
			t.Errorf("Expected total %d, got %d", expectedCalls, total)
		}
		return true // continue
	}

	results, errors := archive.ExtractMultipleWithProgress(files, callback)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	if callCount != expectedCalls {
		t.Errorf("Expected %d callback calls, got %d", expectedCalls, callCount)
	}

	// Test cancellation
	files = []string{"test.txt", "data.txt"}
	callCount = 0

	cancelCallback := func(current, total int) bool {
		callCount++
		return current < 1 // cancel after first file
	}

	results, _ = archive.ExtractMultipleWithProgress(files, cancelCallback)

	if len(results) != 1 {
		t.Errorf("Expected 1 result (cancelled after first), got %d", len(results))
	}

	if callCount != 1 {
		t.Errorf("Expected 1 callback call before cancellation, got %d", callCount)
	}
}

// TestExtractMultiplePattern tests pattern-based multiple extraction
func TestExtractMultiplePattern(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	// Test extracting all .txt files
	results, errors := archive.ExtractMultiplePattern("*.txt")

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Test with no matches
	results, errors = archive.ExtractMultiplePattern("*.spr")

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}
}

// TestExtractMultiplePatternWithProgress tests pattern extraction with progress
func TestExtractMultiplePatternWithProgress(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	callCount := 0
	callback := func(current, total int) bool {
		callCount++
		return true
	}

	results, errors := archive.ExtractMultiplePatternWithProgress("*.txt", callback)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	if callCount != 2 {
		t.Errorf("Expected 2 callback calls, got %d", callCount)
	}
}

// TestExtractAllWithProgress tests extracting all files with progress
func TestExtractAllWithProgress(t *testing.T) {
	grfPath := createTestGRF(t)
	defer os.Remove(grfPath)

	archive, err := Open(grfPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer archive.Close()

	callCount := 0
	callback := func(current, total int) bool {
		callCount++
		return true
	}

	results, errors := archive.ExtractAllWithProgress(callback)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results (all files), got %d", len(results))
	}

	if callCount != 2 {
		t.Errorf("Expected 2 callback calls, got %d", callCount)
	}

	// Verify all files were extracted
	if _, ok := results["test.txt"]; !ok {
		t.Error("Expected test.txt in results")
	}

	if _, ok := results["data.txt"]; !ok {
		t.Error("Expected data.txt in results")
	}
}

// createTestGRF creates a minimal test GRF file for testing
func createTestGRF(t *testing.T) string {
	tmpdir := t.TempDir()
	grfPath := filepath.Join(tmpdir, "test.grf")

	// Create a simple GRF using the Writer
	writer := NewWriter(Version0x200)

	// Add test files
	err := writer.Add("test.txt", []byte("Hello, GRF!"))
	if err != nil {
		t.Fatalf("Add() failed: %v", err)
	}

	err = writer.Add("data.txt", []byte("Test data content"))
	if err != nil {
		t.Fatalf("Add() failed: %v", err)
	}

	// Save to file
	outFile, err := os.Create(grfPath)
	if err != nil {
		t.Fatalf("Create() failed: %v", err)
	}
	defer outFile.Close()

	if _, err = writer.WriteTo(outFile); err != nil {
		t.Fatalf("WriteTo() failed: %v", err)
	}

	return grfPath
}
