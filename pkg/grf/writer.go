package grf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhaori96/ro-toolkit/internal/compress"
)

// Writer represents a GRF archive being built
type Writer struct {
	version Version
	entries map[string]*writerEntry
}

// writerEntry represents a file to be added to the GRF
type writerEntry struct {
	name string
	data []byte
	// For encryption support (future)
	flags byte
}

// NewWriter creates a new GRF writer with the specified version
func NewWriter(version Version) *Writer {
	if version == 0 {
		version = Version0x200 // Default to 0x200
	}

	return &Writer{
		version: version,
		entries: make(map[string]*writerEntry),
	}
}

// Add adds a file to the GRF with the given name and data
// The name should use Windows-style backslashes (e.g., "data\\sprite\\test.spr")
func (w *Writer) Add(name string, data []byte) error {
	// Normalize path separators to backslash
	name = strings.ReplaceAll(name, "/", "\\")

	if name == "" {
		return fmt.Errorf("file name cannot be empty")
	}

	// Store the entry
	w.entries[name] = &writerEntry{
		name:  name,
		data:  data,
		flags: FlagFile, // Default: unencrypted file
	}

	return nil
}

// AddFile adds a file from the filesystem to the GRF
// The name should be the path within the GRF (e.g., "data\\sprite\\test.spr")
// The filePath is the actual file on disk to read
func (w *Writer) AddFile(name string, filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	return w.Add(name, data)
}

// AddDirectory recursively adds all files from a directory to the GRF
// The basePath is the directory to add
// The prefix is prepended to all file names in the GRF (e.g., "data\\")
func (w *Writer) AddDirectory(basePath string, prefix string) error {
	// Normalize prefix
	prefix = strings.ReplaceAll(prefix, "/", "\\")
	if prefix != "" && !strings.HasSuffix(prefix, "\\") {
		prefix += "\\"
	}

	return filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(basePath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Convert to Windows-style path
		relPath = strings.ReplaceAll(relPath, "/", "\\")
		grfPath := prefix + relPath

		// Add the file
		return w.AddFile(grfPath, path)
	})
}

// Save writes the GRF to the specified file
func (w *Writer) Save(filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	_, err = w.WriteTo(f)
	return err
}

// fileData holds information about a file being written to the GRF
type fileData struct {
	entry            *writerEntry
	offset           int64
	compressedData   []byte
	compressedSize   int32
	alignedSize      int32
	decompressedSize int32
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	written, err := cw.w.Write(p)
	cw.n += int64(written)
	return written, err
}

// WriteTo writes the GRF to the specified writer
func (w *Writer) WriteTo(writer io.Writer) (int64, error) {
	// Calculate offsets and compress files
	filesData := make([]fileData, 0, len(w.entries))
	currentOffset := int64(HeaderSize)

	for _, entry := range w.entries {
		// Compress file data
		compressed, err := compress.CompressZlib(entry.data)
		if err != nil {
			return 0, fmt.Errorf("failed to compress file %s: %w", entry.name, err)
		}

		// Calculate aligned size (8-byte alignment)
		alignedSize := int32(((len(compressed) + 7) / 8) * 8)

		fd := fileData{
			entry:            entry,
			offset:           currentOffset,
			compressedData:   compressed,
			compressedSize:   int32(len(compressed)),
			alignedSize:      alignedSize,
			decompressedSize: int32(len(entry.data)),
		}

		filesData = append(filesData, fd)
		currentOffset += int64(alignedSize)
	}

	// Build file table with correct offsets and sizes
	fileTable, err := w.buildFileTable(filesData)
	if err != nil {
		return 0, fmt.Errorf("failed to build file table: %w", err)
	}

	// Compress file table
	compressedTable, err := compress.CompressZlib(fileTable)
	if err != nil {
		return 0, fmt.Errorf("failed to compress file table: %w", err)
	}

	fileTableOffset := currentOffset - int64(HeaderSize)

	// Build and write header
	header := Header{
		Version:         w.version,
		FileTableOffset: fileTableOffset,
		Seed:            0,
		FilesCount:      int32(len(w.entries)) + 7, // +7 is a quirk of the format
	}
	copy(header.Magic[:], "Master of Magic\x00")

	headerData := make([]byte, HeaderSize)
	copy(headerData[0:16], header.Magic[:])
	// Key is zeros (16:30)
	binary.LittleEndian.PutUint32(headerData[30:34], uint32(header.FileTableOffset))
	binary.LittleEndian.PutUint32(headerData[34:38], uint32(header.Seed))
	binary.LittleEndian.PutUint32(headerData[38:42], uint32(header.FilesCount))
	binary.LittleEndian.PutUint16(headerData[42:44], uint16(header.Version))

	counter := &countingWriter{w: writer}

	if _, err := counter.Write(headerData); err != nil {
		return 0, fmt.Errorf("failed to write header: %w", err)
	}

	// Write file data
	for _, fd := range filesData {
		if _, err := counter.Write(fd.compressedData); err != nil {
			return 0, fmt.Errorf("failed to write file data: %w", err)
		}

		// Write padding to align to 8 bytes
		padding := int(fd.alignedSize) - len(fd.compressedData)
		if padding > 0 {
			if _, err := counter.Write(make([]byte, padding)); err != nil {
				return 0, fmt.Errorf("failed to write padding: %w", err)
			}
		}
	}

	// Write file table size
	if err := binary.Write(counter, binary.LittleEndian, uint32(len(compressedTable))); err != nil {
		return 0, fmt.Errorf("failed to write compressed table size: %w", err)
	}
	if err := binary.Write(counter, binary.LittleEndian, uint32(len(fileTable))); err != nil {
		return 0, fmt.Errorf("failed to write decompressed table size: %w", err)
	}

	// Write compressed file table
	if _, err := counter.Write(compressedTable); err != nil {
		return 0, fmt.Errorf("failed to write file table: %w", err)
	}

	return counter.n, nil
}

// buildFileTable builds the file table binary data
func (w *Writer) buildFileTable(filesData []fileData) ([]byte, error) {
	buf := new(bytes.Buffer)

	for _, fd := range filesData {
		// Write filename (null-terminated)
		if _, err := buf.WriteString(fd.entry.name); err != nil {
			return nil, err
		}
		if err := buf.WriteByte(0); err != nil {
			return nil, err
		}

		// Write file entry data
		if err := binary.Write(buf, binary.LittleEndian, fd.compressedSize); err != nil {
			return nil, err
		}
		if err := binary.Write(buf, binary.LittleEndian, fd.alignedSize); err != nil {
			return nil, err
		}
		if err := binary.Write(buf, binary.LittleEndian, fd.decompressedSize); err != nil {
			return nil, err
		}
		if err := buf.WriteByte(fd.entry.flags); err != nil {
			return nil, err
		}
		// Offset is relative to end of header
		relativeOffset := uint32(fd.offset - int64(HeaderSize))
		if err := binary.Write(buf, binary.LittleEndian, relativeOffset); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}
