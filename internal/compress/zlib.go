package compress

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// DecompressZlib decompresses zlib-compressed data
func DecompressZlib(compressed []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress: %w", err)
	}

	return decompressed, nil
}

// DecompressZlibWithSize decompresses zlib data with a known decompressed size
// This is useful for encrypted files where the compressed stream may have padding
func DecompressZlibWithSize(compressed []byte, decompressedSize int) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer reader.Close()

	decompressed := make([]byte, decompressedSize)
	n, err := io.ReadFull(reader, decompressed)
	if err != nil && err != io.ErrUnexpectedEOF {
		return nil, fmt.Errorf("failed to decompress: %w", err)
	}

	return decompressed[:n], nil
}

// CompressZlib compresses data using zlib compression
func CompressZlib(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)

	if _, err := writer.Write(data); err != nil {
		return nil, fmt.Errorf("failed to compress: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close compressor: %w", err)
	}

	return buf.Bytes(), nil
}
