package grf

// Header represents a GRF file header.
//
// The header is always 46 bytes and contains metadata about the archive
// including version, file count, and the offset to the file table.
type Header struct {
	// Magic is the GRF signature: "Master of Magic\0"
	Magic [16]byte

	// Key is the encryption key (14 bytes, usually zeros)
	Key [14]byte

	// FileTableOffset is the offset from end of header to the file table
	FileTableOffset int64

	// Seed is a random value used in version 0x200+
	Seed int32

	// FilesCount is the number of files in the archive (including directories)
	FilesCount int32

	// Version is the GRF format version (0x102, 0x103, 0x200, or 0x300)
	Version Version
}

const (
	// MagicString is the expected magic header value for valid GRF files
	MagicString = "Master of Magic\x00"

	// HeaderSize is the size of the GRF header in bytes (always 46)
	HeaderSize = 46
)

// IsValid checks if the header has a valid magic string.
// Returns true if the magic string matches "Master of Magic\0".
func (h *Header) IsValid() bool {
	return string(h.Magic[:]) == MagicString
}

// IsSupportedVersion checks if the GRF version is supported by this library.
// Supported versions are 0x102, 0x103, 0x200, and 0x300.
func (h *Header) IsSupportedVersion() bool {
	switch h.Version {
	case Version0x102, Version0x103, Version0x200, Version0x300:
		return true
	default:
		return false
	}
}
