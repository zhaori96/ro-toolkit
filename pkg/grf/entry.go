package grf

// Entry represents a file entry in a GRF archive.
//
// Each entry contains metadata about a file including its path,
// compressed/decompressed sizes, encryption flags, and offset in the archive.
type Entry struct {
	// Name is the full path of the file within the archive (e.g., "data\\sprite\\npc\\1_m_01.spr")
	Name string

	// SizeCompressed is the size of the compressed data in bytes
	SizeCompressed int32

	// SizeCompressedAlignment is the aligned compressed size (aligned to 8 bytes) used for disk reads
	SizeCompressedAlignment int32

	// SizeDecompressed is the size of the file after decompression in bytes
	SizeDecompressed int32

	// Flags indicates the entry type and encryption:
	//   0x01 = File (unencrypted)
	//   0x02 = Encrypted flag
	//   0x03 = File + Encrypted (MIXCRYPT)
	//   0x05 = File + DES encryption
	Flags byte

	// Offset is the absolute position of the file data in the archive
	Offset int64
}

const (
	// FlagFile indicates a normal file entry (as opposed to a directory)
	FlagFile byte = 0x01

	// FlagEncrypted indicates the file data is encrypted using Gravity's custom DES
	FlagEncrypted byte = 0x02

	// FlagFileEncrypted is a combination flag for encrypted files (0x01 | 0x02)
	FlagFileEncrypted byte = 0x03
)

// IsFile returns true if this entry represents a file (not a directory).
func (e *Entry) IsFile() bool {
	return e.Flags&FlagFile != 0
}

// IsEncrypted returns true if this entry is encrypted with Gravity's custom DES.
// This includes both DES (0x05) and MIXCRYPT (0x03) encryption.
func (e *Entry) IsEncrypted() bool {
	return e.Flags&FlagEncrypted != 0
}

// CompressionRatio returns the compression ratio as a percentage (0-100).
// A lower value indicates better compression. Returns 0 if the file is empty.
//
// Example: If a 1000 byte file compresses to 300 bytes, this returns 30.0
func (e *Entry) CompressionRatio() float64 {
	if e.SizeDecompressed == 0 {
		return 0
	}
	return float64(e.SizeCompressed) / float64(e.SizeDecompressed) * 100
}
