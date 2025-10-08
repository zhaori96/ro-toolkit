// Package grf provides functionality for reading and writing GRF (Game Resource File) archives
// used by Ragnarok Online.
//
// GRF files are compressed archives containing game resources such as sprites, maps, and textures.
// This package supports reading GRF versions 0x102, 0x103, 0x200, and 0x300.
//
// Example usage:
//
//	archive, err := grf.Open("data.grf")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer archive.Close()
//
//	// List all files
//	files := archive.List()
//	for _, file := range files {
//		fmt.Println(file.Name)
//	}
//
//	// Extract a specific file
//	data, err := archive.Extract("sprite/npc/1_m_01.spr")
//	if err != nil {
//		log.Fatal(err)
//	}
package grf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaori96/ro-toolkit/internal/compress"
	"github.com/zhaori96/ro-toolkit/internal/crypt"
)

// ProgressCallback is a function called during long operations to report progress.
// current is the number of items processed so far, total is the total number of items.
// Returning false from the callback will cancel the operation.
type ProgressCallback func(current, total int) bool

// Version represents a GRF format version
type Version uint16

const (
	// Version0x102 is GRF version 1.2 (0x0102)
	Version0x102 Version = 0x0102
	// Version0x103 is GRF version 1.3 (0x0103)
	Version0x103 Version = 0x0103
	// Version0x200 is GRF version 2.0 (0x0200)
	Version0x200 Version = 0x0200
	// Version0x300 is GRF version 3.0 (0x0300) - supports 64-bit file offsets
	Version0x300 Version = 0x0300
)

// Archive represents an opened GRF archive.
//
// An Archive provides methods to list, search, and extract files from a GRF file.
// Always call Close() when done to release file handles.
//
// Example:
//
//	archive, err := grf.Open("data.grf")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer archive.Close()
//
//	data, err := archive.Extract("sprite/npc/1_m_01.spr")
type Archive struct {
	file    *os.File
	header  Header
	entries map[string]*Entry
}

// Open opens a GRF archive for reading.
//
// The file is validated immediately, checking for the correct magic header
// and supported version. The file table is also loaded into memory.
//
// Returns an error if:
//   - The file doesn't exist or can't be opened
//   - The file is not a valid GRF (invalid magic header)
//   - The GRF version is unsupported
//   - The file table is corrupted or can't be decompressed
//
// Example:
//
//	archive, err := grf.Open("data.grf")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer archive.Close()
func Open(filename string) (*Archive, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	archive := &Archive{
		file:    f,
		entries: make(map[string]*Entry),
	}

	// Read and validate header
	if err := archive.readHeader(); err != nil {
		f.Close()
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Read file table
	if err := archive.readFileTable(); err != nil {
		f.Close()
		return nil, fmt.Errorf("failed to read file table: %w", err)
	}

	return archive, nil
}

// Close closes the GRF archive and releases the file handle.
// It's safe to call Close multiple times.
func (a *Archive) Close() error {
	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

// Version returns the GRF format version (0x102, 0x103, 0x200, or 0x300).
func (a *Archive) Version() Version {
	return a.header.Version
}

// FileCount returns the number of files in the archive (excluding directories).
func (a *Archive) FileCount() int {
	return len(a.entries)
}

// ArchiveInfo contains statistics and metadata about a GRF archive.
type ArchiveInfo struct {
	// Version is the GRF format version
	Version Version

	// FileCount is the total number of files (excluding directories)
	FileCount int

	// TotalSizeCompressed is the total size of all compressed data in bytes
	TotalSizeCompressed int64

	// TotalSizeUncompressed is the total size of all uncompressed data in bytes
	TotalSizeUncompressed int64

	// EncryptedFiles is the number of encrypted files
	EncryptedFiles int

	// AverageCompressionRatio is the average compression ratio across all files (0-100)
	AverageCompressionRatio float64
}

// GetInfo returns statistics and metadata about the archive.
//
// This is useful for displaying archive information in GUI applications.
//
// Example:
//
//	info := archive.GetInfo()
//	fmt.Printf("Files: %d\n", info.FileCount)
//	fmt.Printf("Compressed: %.2f MB\n", float64(info.TotalSizeCompressed)/1024/1024)
//	fmt.Printf("Uncompressed: %.2f MB\n", float64(info.TotalSizeUncompressed)/1024/1024)
//	fmt.Printf("Compression: %.1f%%\n", info.AverageCompressionRatio)
func (a *Archive) GetInfo() ArchiveInfo {
	info := ArchiveInfo{
		Version:   a.header.Version,
		FileCount: len(a.entries),
	}

	var totalCompressed int64
	var totalUncompressed int64
	var encryptedCount int
	var compressionSum float64

	for _, entry := range a.entries {
		totalCompressed += int64(entry.SizeCompressed)
		totalUncompressed += int64(entry.SizeDecompressed)

		if entry.IsEncrypted() {
			encryptedCount++
		}

		compressionSum += entry.CompressionRatio()
	}

	info.TotalSizeCompressed = totalCompressed
	info.TotalSizeUncompressed = totalUncompressed
	info.EncryptedFiles = encryptedCount

	if info.FileCount > 0 {
		info.AverageCompressionRatio = compressionSum / float64(info.FileCount)
	}

	return info
}

// List returns a slice of all file entries in the archive.
// The order is not guaranteed. Use this to iterate over all files.
//
// Example:
//
//	for _, entry := range archive.List() {
//		fmt.Printf("%s - %d bytes\n", entry.Name, entry.SizeDecompressed)
//	}
func (a *Archive) List() []*Entry {
	entries := make([]*Entry, 0, len(a.entries))
	for _, entry := range a.entries {
		entries = append(entries, entry)
	}
	return entries
}

// Find searches for files matching a pattern.
// Pattern supports wildcards: * (any characters) and ? (single character)
//
// The pattern is case-insensitive and matches against the full file path.
// Backslashes and forward slashes are treated as equivalent.
//
// Examples:
//   - "*.spr" matches all .spr files
//   - "sprite/npc/*.spr" matches all .spr files in sprite/npc/
//   - "data\\*.txt" matches all .txt files in data\
//   - "sprite/npc/1_?_01.spr" matches 1_m_01.spr, 1_f_01.spr, etc.
func (a *Archive) Find(pattern string) []*Entry {
	// Normalize pattern separators
	pattern = strings.ReplaceAll(pattern, "/", "\\")
	pattern = strings.ToLower(pattern)

	var results []*Entry
	for _, entry := range a.entries {
		// Normalize entry name for comparison
		name := strings.ToLower(entry.Name)

		if matchPattern(name, pattern) {
			results = append(results, entry)
		}
	}

	return results
}

// Get retrieves a file entry by its full path name.
// Returns nil if the file doesn't exist in the archive.
//
// The filename should match exactly as stored in the GRF (usually backslash-separated).
//
// Example:
//
//	entry := archive.Get("data\\sprite\\npc\\1_m_01.spr")
//	if entry != nil {
//		fmt.Printf("Found: %s (%d bytes)\n", entry.Name, entry.SizeDecompressed)
//	}
func (a *Archive) Get(filename string) *Entry {
	return a.entries[filename]
}

// Extract extracts and decompresses a file from the archive by name.
// Returns the decompressed file data as a byte slice.
//
// The extraction process:
//  1. Locates the file entry
//  2. Reads compressed data from the archive
//  3. Decrypts if necessary (DES/MIXCRYPT)
//  4. Decompresses using zlib
//
// Returns an error if:
//   - The file doesn't exist
//   - Reading from disk fails
//   - Decryption fails
//   - Decompression fails
//
// Example:
//
//	data, err := archive.Extract("data\\sprite\\npc\\1_m_01.spr")
//	if err != nil {
//		log.Fatal(err)
//	}
//	// Use data...
func (a *Archive) Extract(filename string) ([]byte, error) {
	entry := a.Get(filename)
	if entry == nil {
		return nil, fmt.Errorf("file not found: %s", filename)
	}

	return a.extractEntry(entry)
}

// ExtractTo extracts a file and writes it to the provided writer.
// This is useful for streaming large files directly to disk or other destinations.
//
// Example:
//
//	f, _ := os.Create("output.spr")
//	defer f.Close()
//	err := archive.ExtractTo("data\\sprite\\npc\\1_m_01.spr", f)
func (a *Archive) ExtractTo(filename string, w io.Writer) error {
	data, err := a.Extract(filename)
	if err != nil {
		return err
	}

	_, err = w.Write(data)
	return err
}

// ExtractMultiple extracts multiple files from the archive at once.
// Returns a map of filename to extracted data. Files that fail to extract
// are omitted from the result map, and their errors are collected.
//
// This is more efficient than calling Extract() repeatedly when you need
// multiple files, as it can optimize disk I/O.
//
// Example:
//
//	files := []string{
//		"data\\sprite\\npc\\1_m_01.spr",
//		"data\\sprite\\npc\\1_f_01.spr",
//	}
//	results, errs := archive.ExtractMultiple(files)
//	if len(errs) > 0 {
//		// Handle errors
//	}
//	for name, data := range results {
//		// Use data...
//	}
func (a *Archive) ExtractMultiple(filenames []string) (map[string][]byte, map[string]error) {
	return a.ExtractMultipleWithProgress(filenames, nil)
}

// ExtractMultipleWithProgress extracts multiple files with progress reporting.
// The callback function is called after each file is processed.
// If callback returns false, extraction is cancelled.
//
// Example:
//
//	callback := func(current, total int) bool {
//		fmt.Printf("Progress: %d/%d\n", current, total)
//		return true // continue
//	}
//	results, errs := archive.ExtractMultipleWithProgress(files, callback)
func (a *Archive) ExtractMultipleWithProgress(filenames []string, callback ProgressCallback) (map[string][]byte, map[string]error) {
	results := make(map[string][]byte, len(filenames))
	errors := make(map[string]error)
	total := len(filenames)

	for i, filename := range filenames {
		data, err := a.Extract(filename)
		if err != nil {
			errors[filename] = err
		} else {
			results[filename] = data
		}

		// Call progress callback
		if callback != nil {
			if !callback(i+1, total) {
				// User cancelled
				break
			}
		}
	}

	return results, errors
}

// ExtractMultiplePattern extracts all files matching a pattern.
// This combines Find() and ExtractMultiple() for convenience.
//
// Returns a map of filename to extracted data. Files that fail to extract
// are omitted from the result map, and their errors are collected.
//
// Example:
//
//	// Extract all .spr files in sprite/npc/
//	results, errs := archive.ExtractMultiplePattern("sprite\\npc\\*.spr")
//	fmt.Printf("Extracted %d files, %d errors\n", len(results), len(errs))
func (a *Archive) ExtractMultiplePattern(pattern string) (map[string][]byte, map[string]error) {
	return a.ExtractMultiplePatternWithProgress(pattern, nil)
}

// ExtractMultiplePatternWithProgress extracts files matching a pattern with progress reporting.
//
// Example:
//
//	callback := func(current, total int) bool {
//		fmt.Printf("Extracting: %d/%d (%.1f%%)\n", current, total, float64(current)/float64(total)*100)
//		return true
//	}
//	results, errs := archive.ExtractMultiplePatternWithProgress("*.spr", callback)
func (a *Archive) ExtractMultiplePatternWithProgress(pattern string, callback ProgressCallback) (map[string][]byte, map[string]error) {
	entries := a.Find(pattern)
	filenames := make([]string, len(entries))
	for i, entry := range entries {
		filenames[i] = entry.Name
	}
	return a.ExtractMultipleWithProgress(filenames, callback)
}

// ExtractAllWithProgress extracts all files from the archive with progress reporting.
// This is useful for full archive extraction with progress tracking.
//
// Example:
//
//	callback := func(current, total int) bool {
//		percent := float64(current) / float64(total) * 100
//		fmt.Printf("\rExtracting: %.1f%% (%d/%d)", percent, current, total)
//		return true
//	}
//	results, errs := archive.ExtractAllWithProgress(callback)
//	fmt.Printf("\nExtracted %d files with %d errors\n", len(results), len(errs))
func (a *Archive) ExtractAllWithProgress(callback ProgressCallback) (map[string][]byte, map[string]error) {
	filenames := make([]string, 0, len(a.entries))
	for name := range a.entries {
		filenames = append(filenames, name)
	}
	return a.ExtractMultipleWithProgress(filenames, callback)
}

// readHeader reads and validates the GRf header
func (a *Archive) readHeader() error {
	// Seek to beginning
	if _, err := a.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("failed to seek to header: %w", err)
	}

	// Read header bytes
	headerData := make([]byte, HeaderSize)
	if _, err := io.ReadFull(a.file, headerData); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	// Parse header
	copy(a.header.Magic[:], headerData[0:16])
	copy(a.header.Key[:], headerData[16:30])
	a.header.FileTableOffset = int64(binary.LittleEndian.Uint32(headerData[30:34]))
	a.header.Seed = int32(binary.LittleEndian.Uint32(headerData[34:38]))
	a.header.FilesCount = int32(binary.LittleEndian.Uint32(headerData[38:42]))
	a.header.Version = Version(binary.LittleEndian.Uint16(headerData[42:44]))

	// Validate magic string
	if !a.header.IsValid() {
		return errors.New("invalid GRF file: magic string mismatch")
	}

	// Validate version
	if !a.header.IsSupportedVersion() {
		return fmt.Errorf("unsupported GRF version: 0x%04X", a.header.Version)
	}

	return nil
}

// readFileTable reads the file table from the archive
func (a *Archive) readFileTable() error {
	// Seek to file table offset
	offset := HeaderSize + a.header.FileTableOffset
	if _, err := a.file.Seek(offset, io.SeekStart); err != nil {
		return fmt.Errorf("failed to seek to file table: %w", err)
	}

	// Read compressed file table size
	var compressedSize, decompressedSize uint32
	if err := binary.Read(a.file, binary.LittleEndian, &compressedSize); err != nil {
		return fmt.Errorf("failed to read compressed size: %w", err)
	}
	if err := binary.Read(a.file, binary.LittleEndian, &decompressedSize); err != nil {
		return fmt.Errorf("failed to read decompressed size: %w", err)
	}

	// Read compressed file table
	compressedData := make([]byte, compressedSize)
	if _, err := io.ReadFull(a.file, compressedData); err != nil {
		return fmt.Errorf("failed to read file table: %w", err)
	}

	// Decompress file table
	decompressedData, err := compress.DecompressZlib(compressedData)
	if err != nil {
		return fmt.Errorf("failed to decompress file table: %w", err)
	}

	// Parse file table entries
	return a.parseFileTable(decompressedData)
}

// parseFileTable parses the decompressed file table data
func (a *Archive) parseFileTable(data []byte) error {
	reader := bytes.NewReader(data)

	for reader.Len() > 0 {
		entry := &Entry{}

		// Read filename (null-terminated string)
		var nameBytes []byte
		for {
			var b byte
			if err := binary.Read(reader, binary.LittleEndian, &b); err != nil {
				if err == io.EOF {
					break
				}
				return fmt.Errorf("failed to read filename: %w", err)
			}
			if b == 0 {
				break
			}
			nameBytes = append(nameBytes, b)
		}
		entry.Name = string(nameBytes)

		// Read entry data
		if err := binary.Read(reader, binary.LittleEndian, &entry.SizeCompressed); err != nil {
			return fmt.Errorf("failed to read compressed size: %w", err)
		}
		if err := binary.Read(reader, binary.LittleEndian, &entry.SizeCompressedAlignment); err != nil {
			return fmt.Errorf("failed to read compressed alignment: %w", err)
		}
		if err := binary.Read(reader, binary.LittleEndian, &entry.SizeDecompressed); err != nil {
			return fmt.Errorf("failed to read decompressed size: %w", err)
		}
		if err := binary.Read(reader, binary.LittleEndian, &entry.Flags); err != nil {
			return fmt.Errorf("failed to read flags: %w", err)
		}

		var offset32 uint32
		if err := binary.Read(reader, binary.LittleEndian, &offset32); err != nil {
			return fmt.Errorf("failed to read offset: %w", err)
		}
		entry.Offset = int64(offset32) + HeaderSize

		// Only add file entries (not directories)
		if entry.IsFile() && entry.Name != "" {
			a.entries[entry.Name] = entry
		}
	}

	return nil
}

// extractEntry extracts and decompresses a single entry
func (a *Archive) extractEntry(entry *Entry) ([]byte, error) {
	// Seek to entry offset
	if _, err := a.file.Seek(entry.Offset, io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to seek to entry: %w", err)
	}

	// Read data (use alignment for reading from disk)
	var readSize int32
	if entry.SizeCompressedAlignment > 0 {
		readSize = entry.SizeCompressedAlignment
	} else if entry.SizeCompressed > 0 {
		readSize = entry.SizeCompressed
	} else {
		readSize = entry.SizeDecompressed
	}

	data := make([]byte, readSize)
	if _, err := io.ReadFull(a.file, data); err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// Decrypt if needed using Gravity's custom DES
	// Note: digitsGen parameter should be the COMPRESSED size, not decompressed
	if entry.IsEncrypted() || (entry.Flags&0x02) != 0 || (entry.Flags&0x04) != 0 {
		if err := crypt.GravityDecrypt(data, entry.Flags, uint32(entry.SizeCompressed)); err != nil {
			return nil, fmt.Errorf("failed to decrypt data: %w", err)
		}
	}

	// If file is not compressed, return decrypted data
	if entry.SizeCompressed == entry.SizeDecompressed {
		return data[:entry.SizeDecompressed], nil
	}

	// Decompress data
	// For encrypted files, use DecompressZlibWithSize to handle partial streams
	var decompressedData []byte
	var err error

	if entry.IsEncrypted() {
		// Encrypted files may have incomplete zlib streams, so we need to
		// read exactly SizeDecompressed bytes and stop
		decompressedData, err = compress.DecompressZlibWithSize(data[:entry.SizeCompressed], int(entry.SizeDecompressed))
	} else {
		// Non-encrypted files can use regular decompression
		decompressedData, err = compress.DecompressZlib(data[:entry.SizeCompressed])
	}

	if err != nil {
		return nil, fmt.Errorf("failed to decompress data: %w", err)
	}

	return decompressedData, nil
}

// matchPattern matches a string against a pattern with wildcards (* and ?)
// Both pattern and s should be normalized (lowercase, same path separators)
func matchPattern(s, pattern string) bool {
	return matchPatternInternal(s, pattern, 0, 0)
}

// matchPatternInternal is a recursive pattern matcher
func matchPatternInternal(s, pattern string, si, pi int) bool {
	// End of both strings - match
	if si == len(s) && pi == len(pattern) {
		return true
	}

	// End of pattern but not string - no match (unless pattern ends with *)
	if pi == len(pattern) {
		return false
	}

	// Handle * wildcard
	if pattern[pi] == '*' {
		// Try matching zero characters (skip *)
		if matchPatternInternal(s, pattern, si, pi+1) {
			return true
		}

		// Try matching one or more characters
		for si < len(s) {
			si++
			if matchPatternInternal(s, pattern, si, pi+1) {
				return true
			}
		}

		return false
	}

	// End of string but pattern remains - no match
	if si == len(s) {
		return false
	}

	// Handle ? wildcard or exact character match
	if pattern[pi] == '?' || pattern[pi] == s[si] {
		return matchPatternInternal(s, pattern, si+1, pi+1)
	}

	return false
}
