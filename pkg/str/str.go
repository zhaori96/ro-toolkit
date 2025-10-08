// Package str provides functionality for reading STR (Effect) files
// used by Ragnarok Online.
//
// STR files define visual effects and animations for skills, maps, and other
// game elements. They contain keyframes and layers that reference sprite files.
//
// This is a basic implementation supporting reading STR file metadata and
// structure. Full effect rendering is not implemented.
//
// Example usage:
//
//	data, err := os.ReadFile("effect.str")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	effect, err := str.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	fmt.Printf("Effect has %d frames\n", effect.MaxKey)
//	fmt.Printf("FPS: %d\n", effect.FPS)
package str

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// Version represents a STR format version
type Version uint32

const (
	// Version14 is STR version 1.4
	Version14 Version = 0x94
)

// Effect represents a STR effect file.
//
// An effect contains multiple layers, each with its own animation timeline.
// Each layer references a texture (usually a BMP file).
type Effect struct {
	// Header contains version and metadata
	Header Header

	// FPS is the frames per second for animation playback
	FPS uint32

	// MaxKey is the maximum keyframe index
	MaxKey uint32

	// Layers contains all effect layers
	Layers []Layer
}

// Header represents the STR file header
type Header struct {
	// Magic should be "STRM" (0x4D525453)
	Magic [4]byte

	// Version is the file format version
	Version Version

	// Reserved padding
	Reserved [2]byte
}

// Layer represents a single effect layer
type Layer struct {
	// TextureCount is the number of textures for this layer
	TextureCount uint32

	// Textures contains texture filenames (usually BMP files)
	Textures []string

	// KeyFrameCount is the number of keyframes
	KeyFrameCount uint32

	// KeyFrames contains animation keyframes
	KeyFrames []KeyFrame
}

// KeyFrame represents an animation keyframe
type KeyFrame struct {
	// Frame is the frame number
	Frame uint32

	// Type is the keyframe type
	Type uint32

	// Position is the X, Y position
	Position [2]float32

	// UV coordinates (texture mapping)
	UV [8]float32

	// XY coordinates (quad corners)
	XY [8]float32

	// TexID is the texture index
	TexID float32

	// AnimType is the animation type
	AnimType uint32

	// AnimDelay is the animation delay
	AnimDelay float32

	// Angle is the rotation angle
	Angle float32

	// Color is RGBA color
	Color [4]float32

	// SrcAlpha is the source alpha blend mode
	SrcAlpha uint32

	// DestAlpha is the destination alpha blend mode
	DestAlpha uint32

	// MTPreset is the material preset
	MTPreset uint32
}

// IsValid checks if the header has a valid magic number
func (h *Header) IsValid() bool {
	return string(h.Magic[:]) == "STRM"
}

// Decode decodes a STR file from raw bytes.
//
// Returns an error if the file is corrupted or has an invalid format.
//
// Example:
//
//	data, _ := os.ReadFile("effect.str")
//	effect, err := str.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("FPS: %d, MaxKey: %d\n", effect.FPS, effect.MaxKey)
func Decode(data []byte) (*Effect, error) {
	reader := bytes.NewReader(data)
	effect := &Effect{}

	// Read header
	if err := effect.readHeader(reader); err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Read FPS
	if err := binary.Read(reader, binary.LittleEndian, &effect.FPS); err != nil {
		return nil, fmt.Errorf("failed to read FPS: %w", err)
	}

	// Read MaxKey
	if err := binary.Read(reader, binary.LittleEndian, &effect.MaxKey); err != nil {
		return nil, fmt.Errorf("failed to read MaxKey: %w", err)
	}

	// Read layer count
	var layerCount uint32
	if err := binary.Read(reader, binary.LittleEndian, &layerCount); err != nil {
		return nil, fmt.Errorf("failed to read layer count: %w", err)
	}

	// Skip reserved bytes
	reader.Seek(16, io.SeekCurrent)

	// Read layers
	effect.Layers = make([]Layer, layerCount)
	for i := uint32(0); i < layerCount; i++ {
		if err := effect.readLayer(reader, &effect.Layers[i]); err != nil {
			return nil, fmt.Errorf("failed to read layer %d: %w", i, err)
		}
	}

	return effect, nil
}

// readHeader reads and validates the STR header
func (e *Effect) readHeader(r *bytes.Reader) error {
	if err := binary.Read(r, binary.LittleEndian, &e.Header.Magic); err != nil {
		return fmt.Errorf("failed to read magic: %w", err)
	}

	if !e.Header.IsValid() {
		return fmt.Errorf("invalid STR file: magic should be 'STRM', got '%s'", string(e.Header.Magic[:]))
	}

	if err := binary.Read(r, binary.LittleEndian, &e.Header.Version); err != nil {
		return fmt.Errorf("failed to read version: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &e.Header.Reserved); err != nil {
		return fmt.Errorf("failed to read reserved: %w", err)
	}

	return nil
}

// readLayer reads a single layer
func (e *Effect) readLayer(r *bytes.Reader, layer *Layer) error {
	// Read texture count
	if err := binary.Read(r, binary.LittleEndian, &layer.TextureCount); err != nil {
		return fmt.Errorf("failed to read texture count: %w", err)
	}

	// Read textures
	layer.Textures = make([]string, layer.TextureCount)
	for i := uint32(0); i < layer.TextureCount; i++ {
		// Read texture name length
		var nameLen uint32
		if err := binary.Read(r, binary.LittleEndian, &nameLen); err != nil {
			return fmt.Errorf("failed to read texture name length: %w", err)
		}

		// Read texture name
		nameBytes := make([]byte, nameLen)
		if _, err := r.Read(nameBytes); err != nil {
			return fmt.Errorf("failed to read texture name: %w", err)
		}

		layer.Textures[i] = string(nameBytes)
	}

	// Read keyframe count
	if err := binary.Read(r, binary.LittleEndian, &layer.KeyFrameCount); err != nil {
		return fmt.Errorf("failed to read keyframe count: %w", err)
	}

	// Read keyframes
	layer.KeyFrames = make([]KeyFrame, layer.KeyFrameCount)
	for i := uint32(0); i < layer.KeyFrameCount; i++ {
		if err := e.readKeyFrame(r, &layer.KeyFrames[i]); err != nil {
			return fmt.Errorf("failed to read keyframe %d: %w", i, err)
		}
	}

	return nil
}

// readKeyFrame reads a single keyframe
func (e *Effect) readKeyFrame(r *bytes.Reader, kf *KeyFrame) error {
	if err := binary.Read(r, binary.LittleEndian, &kf.Frame); err != nil {
		return fmt.Errorf("failed to read frame: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.Type); err != nil {
		return fmt.Errorf("failed to read type: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.Position); err != nil {
		return fmt.Errorf("failed to read position: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.UV); err != nil {
		return fmt.Errorf("failed to read UV: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.XY); err != nil {
		return fmt.Errorf("failed to read XY: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.TexID); err != nil {
		return fmt.Errorf("failed to read TexID: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.AnimType); err != nil {
		return fmt.Errorf("failed to read AnimType: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.AnimDelay); err != nil {
		return fmt.Errorf("failed to read AnimDelay: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.Angle); err != nil {
		return fmt.Errorf("failed to read Angle: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.Color); err != nil {
		return fmt.Errorf("failed to read Color: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.SrcAlpha); err != nil {
		return fmt.Errorf("failed to read SrcAlpha: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.DestAlpha); err != nil {
		return fmt.Errorf("failed to read DestAlpha: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &kf.MTPreset); err != nil {
		return fmt.Errorf("failed to read MTPreset: %w", err)
	}

	return nil
}

// LayerCount returns the number of layers in the effect
func (e *Effect) LayerCount() int {
	return len(e.Layers)
}

// Duration returns the effect duration in seconds
func (e *Effect) Duration() float64 {
	if e.FPS == 0 {
		return 0
	}
	return float64(e.MaxKey) / float64(e.FPS)
}
