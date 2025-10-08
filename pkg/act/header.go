package act

// Header represents the ACT file header.
//
// The header contains version and action count information.
type Header struct {
	// Magic should be "AC" (0x41, 0x43)
	Magic [2]byte

	// MinorVersion ranges from 0-5 (e.g., 2.5 has minor=5)
	MinorVersion uint8

	// MajorVersion is always 2 for RO ACT files
	MajorVersion uint8

	// ActionCount is the number of animation sequences in the file
	ActionCount uint16
}

// IsValid checks if the header has a valid magic number ("AC").
func (h *Header) IsValid() bool {
	return h.Magic[0] == 'A' && h.Magic[1] == 'C'
}

// GetVersion returns the ACT version as a float.
// Examples: 2.0, 2.1, 2.2, 2.3, 2.4, 2.5
func (h *Header) GetVersion() Version {
	return Version(float32(h.MajorVersion) + float32(h.MinorVersion)/10.0)
}

// IsSupportedVersion checks if this ACT version is supported by this library.
// Supported versions are 2.0 through 2.5.
func (h *Header) IsSupportedVersion() bool {
	v := h.GetVersion()
	return v >= Version20 && v <= Version25
}
