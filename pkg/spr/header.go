package spr

// Header represents the SPR file header.
//
// The header contains version information and counts for different image types.
type Header struct {
	// Magic should be "SP" (0x53, 0x50)
	Magic [2]byte

	// MinorVersion is 0 or 1 (represents .0 or .1 in version number)
	MinorVersion uint8

	// MajorVersion is 1 or 2 (SPR 1.x or 2.x)
	MajorVersion uint8

	// IndexedCount is the number of paletized (8-bit indexed) images
	IndexedCount uint16

	// BgraCount is the number of true color (32-bit BGRA) images (v2.0+ only)
	BgraCount uint16
}

// IsValid checks if the header has a valid magic number ("SP").
func (h *Header) IsValid() bool {
	return h.Magic[0] == 'S' && h.Magic[1] == 'P'
}

// GetVersion returns the SPR version as a float.
// Examples: 1.0, 2.0, 2.1
func (h *Header) GetVersion() Version {
	return Version(float64(h.MajorVersion) + float64(h.MinorVersion)/10.0)
}

// IsSupportedVersion checks if this SPR version is supported by this library.
// Supported versions are 1.0, 2.0, and 2.1.
func (h *Header) IsSupportedVersion() bool {
	v := h.GetVersion()
	return v == Version10 || v == Version20 || v == Version21
}
