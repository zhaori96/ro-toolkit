// Package act provides functionality for reading and writing ACT (Animation) files
// used by Ragnarok Online.
//
// ACT files contain sprite animations composed of actions, frames, and layers.
// This package supports reading ACT versions 2.0 through 2.5.
//
// Example usage:
//
//	data, err := os.ReadFile("sprite.act")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	anim, err := act.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Get information
//	fmt.Printf("Actions: %d\n", len(anim.Actions))
//	fmt.Printf("First action frames: %d\n", len(anim.Actions[0].Frames))
package act

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// Version represents an ACT format version
type Version float32

const (
	// Version20 is ACT version 2.0 (adds color, scale, rotation)
	Version20 Version = 2.0
	// Version21 is ACT version 2.1 (adds sound files)
	Version21 Version = 2.1
	// Version22 is ACT version 2.2 (adds animation speed per action)
	Version22 Version = 2.2
	// Version23 is ACT version 2.3 (adds anchor points)
	Version23 Version = 2.3
	// Version24 is ACT version 2.4 (adds separate ScaleY)
	Version24 Version = 2.4
	// Version25 is ACT version 2.5 (adds width/height to layers)
	Version25 Version = 2.5
)

// SpriteType represents the type of sprite referenced by a layer
type SpriteType int32

const (
	// SpriteTypeIndexed8 references an Indexed8 sprite
	SpriteTypeIndexed8 SpriteType = 0
	// SpriteTypeBgra32 references a Bgra32 sprite
	SpriteTypeBgra32 SpriteType = 1
)

// Animation represents a complete ACT animation file.
//
// An ACT file defines animations for sprites, organized as a collection of actions.
// Each action contains multiple frames, and each frame has layers of sprites.
type Animation struct {
	// Header contains version and action count information
	Header Header

	// Actions is the list of animation sequences (e.g., idle, walk, attack)
	Actions []Action

	// SoundFiles lists sound effect filenames (v2.1+ only)
	SoundFiles []string
}

// Action represents a single animation sequence (e.g., walk, attack, idle).
//
// An action is composed of multiple frames played in sequence.
type Action struct {
	// AnimationSpeed controls playback speed (multiply by 25ms for frame interval)
	// Example: speed=4.0 means 100ms per frame (4 * 25ms)
	AnimationSpeed float32

	// Frames contains all animation frames for this action
	Frames []Frame
}

// Frame represents a single animation frame.
//
// Each frame can have multiple sprite layers composited together,
// optional sound effects, and anchor points for alignment.
type Frame struct {
	// Layers are sprite images composited to form this frame
	Layers []Layer

	// SoundID references a sound file (index into SoundFiles array, -1 for none)
	SoundID int32

	// Anchors are attachment points for weapon sprites or other sprites (v2.3+ only)
	Anchors []Anchor
}

// Layer represents a single sprite layer within a frame.
//
// Layers are rendered with transformations (position, rotation, scale, mirror, color).
// Multiple layers can be composed to create complex sprites.
type Layer struct {
	// OffsetX is the horizontal position offset from the center
	OffsetX int32

	// OffsetY is the vertical position offset from the center
	OffsetY int32

	// SpriteIndex references which sprite frame to use from the SPR file
	SpriteIndex int32

	// Mirror flips the sprite horizontally if true
	Mirror bool

	// Color tint applied to the sprite (RGBA)
	Color Color

	// ScaleX is the horizontal scale factor (1.0 = normal size)
	ScaleX float32

	// ScaleY is the vertical scale factor (1.0 = normal size, v2.4+ only)
	ScaleY float32

	// Rotation angle in degrees (rotation support varies by version)
	Rotation int32

	// SpriteType indicates if this references an indexed or BGRA sprite
	SpriteType SpriteType

	// Width of the layer (v2.5+ only)
	Width int32

	// Height of the layer (v2.5+ only)
	Height int32
}

// Color represents an RGBA color value for sprite tinting.
type Color struct {
	R, G, B, A uint8
}

// Anchor represents an attachment point for aligning sprites.
//
// Anchors are used to attach weapon sprites, effects, or other sprites
// to specific points on a character (v2.3+ only).
type Anchor struct {
	// Unknown field (purpose unclear, usually zeros)
	Unknown [4]byte

	// OffsetX is the horizontal position of the anchor point
	OffsetX int32

	// OffsetY is the vertical position of the anchor point
	OffsetY int32

	// Other field (purpose unclear)
	Other int32
}

// Decode decodes an ACT file from raw bytes.
//
// The decoding process:
//  1. Reads and validates the header
//  2. Reads all actions, frames, and layers
//  3. Reads sound files (v2.1+)
//  4. Reads animation speeds (v2.2+)
//
// Returns an error if the file is corrupted or has an unsupported version.
//
// Example:
//
//	data, _ := os.ReadFile("sprite.act")
//	anim, err := act.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("%d actions with %d frames each\n",
//		anim.ActionCount(), len(anim.Actions[0].Frames))
func Decode(data []byte) (*Animation, error) {
	reader := bytes.NewReader(data)
	anim := &Animation{}

	// Read header
	if err := anim.readHeader(reader); err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Read actions
	if err := anim.readActions(reader); err != nil {
		return nil, fmt.Errorf("failed to read actions: %w", err)
	}

	// Read sound files (v2.1+)
	if anim.Header.GetVersion() >= Version21 {
		if err := anim.readSoundFiles(reader); err != nil {
			// Non-fatal: some files may not have sound data
			// Continue without sounds
		}
	}

	// Read animation speeds (v2.2+)
	if anim.Header.GetVersion() >= Version22 {
		if err := anim.readAnimationSpeeds(reader); err != nil {
			// Non-fatal: use default speeds
		}
	}

	return anim, nil
}

// ActionCount returns the number of actions (animation sequences) in this file.
//
// Typical RO sprites have 8-64 actions for different character poses and animations.
func (a *Animation) ActionCount() int {
	return len(a.Actions)
}

// readHeader reads and validates the ACT header
func (a *Animation) readHeader(r *bytes.Reader) error {
	if err := binary.Read(r, binary.LittleEndian, &a.Header.Magic); err != nil {
		return fmt.Errorf("failed to read magic: %w", err)
	}

	if !a.Header.IsValid() {
		return fmt.Errorf("invalid ACT file: magic should be 'AC'")
	}

	if err := binary.Read(r, binary.LittleEndian, &a.Header.MinorVersion); err != nil {
		return fmt.Errorf("failed to read minor version: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &a.Header.MajorVersion); err != nil {
		return fmt.Errorf("failed to read major version: %w", err)
	}

	// Position should be at 4 now
	// Read number of actions (uint16)
	if err := binary.Read(r, binary.LittleEndian, &a.Header.ActionCount); err != nil {
		return fmt.Errorf("failed to read action count: %w", err)
	}

	// Skip 10 reserved bytes
	if _, err := r.Seek(16, io.SeekStart); err != nil {
		return fmt.Errorf("failed to seek past reserved bytes: %w", err)
	}

	return nil
}

// readActions reads all animation actions
func (a *Animation) readActions(r *bytes.Reader) error {
	a.Actions = make([]Action, a.Header.ActionCount)

	for i := range a.Actions {
		if err := a.readAction(r, &a.Actions[i]); err != nil {
			return fmt.Errorf("failed to read action %d: %w", i, err)
		}
	}

	return nil
}

// readAction reads a single action
func (a *Animation) readAction(r *bytes.Reader, action *Action) error {
	// Default animation speed
	action.AnimationSpeed = 6.0

	var frameCount int32
	if err := binary.Read(r, binary.LittleEndian, &frameCount); err != nil {
		return fmt.Errorf("failed to read frame count: %w", err)
	}

	action.Frames = make([]Frame, frameCount)

	for i := range action.Frames {
		if err := a.readFrame(r, &action.Frames[i]); err != nil {
			return fmt.Errorf("failed to read frame %d: %w", i, err)
		}
	}

	return nil
}

// readFrame reads a single frame
func (a *Animation) readFrame(r *bytes.Reader, frame *Frame) error {
	frame.SoundID = -1 // Default: no sound

	// Skip 32 reserved bytes
	reserved := make([]byte, 32)
	if _, err := r.Read(reserved); err != nil {
		return fmt.Errorf("failed to read reserved bytes: %w", err)
	}

	// Read layer count
	var layerCount int32
	if err := binary.Read(r, binary.LittleEndian, &layerCount); err != nil {
		return fmt.Errorf("failed to read layer count: %w", err)
	}

	frame.Layers = make([]Layer, layerCount)

	// Read all layers
	for i := range frame.Layers {
		if err := a.readLayer(r, &frame.Layers[i]); err != nil {
			return fmt.Errorf("failed to read layer %d: %w", i, err)
		}
	}

	// Read sound ID (v2.0+)
	version := a.Header.GetVersion()
	if version >= Version20 {
		if err := binary.Read(r, binary.LittleEndian, &frame.SoundID); err != nil {
			return fmt.Errorf("failed to read sound ID: %w", err)
		}
	}

	// Read anchors (v2.3+)
	if version >= Version23 {
		var anchorCount int32
		if err := binary.Read(r, binary.LittleEndian, &anchorCount); err != nil {
			return fmt.Errorf("failed to read anchor count: %w", err)
		}

		frame.Anchors = make([]Anchor, anchorCount)

		for i := range frame.Anchors {
			if err := binary.Read(r, binary.LittleEndian, &frame.Anchors[i]); err != nil {
				return fmt.Errorf("failed to read anchor %d: %w", i, err)
			}
		}
	}

	return nil
}

// readLayer reads a single layer
func (a *Animation) readLayer(r *bytes.Reader, layer *Layer) error {
	// Default values
	layer.Color = Color{R: 255, G: 255, B: 255, A: 255}
	layer.ScaleX = 1.0
	layer.ScaleY = 1.0

	// Read base fields
	if err := binary.Read(r, binary.LittleEndian, &layer.OffsetX); err != nil {
		return fmt.Errorf("failed to read offsetX: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &layer.OffsetY); err != nil {
		return fmt.Errorf("failed to read offsetY: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &layer.SpriteIndex); err != nil {
		return fmt.Errorf("failed to read sprite index: %w", err)
	}

	// Mirror is stored as int32
	var mirrorInt int32
	if err := binary.Read(r, binary.LittleEndian, &mirrorInt); err != nil {
		return fmt.Errorf("failed to read mirror: %w", err)
	}
	layer.Mirror = mirrorInt != 0

	// Read v2.0+ fields
	version := a.Header.GetVersion()
	if version >= Version20 {
		if err := binary.Read(r, binary.LittleEndian, &layer.Color); err != nil {
			return fmt.Errorf("failed to read color: %w", err)
		}

		if err := binary.Read(r, binary.LittleEndian, &layer.ScaleX); err != nil {
			return fmt.Errorf("failed to read scaleX: %w", err)
		}

		// ScaleY = ScaleX for versions < 2.4
		layer.ScaleY = layer.ScaleX

		// Separate ScaleY in v2.4+
		if version >= Version24 {
			if err := binary.Read(r, binary.LittleEndian, &layer.ScaleY); err != nil {
				return fmt.Errorf("failed to read scaleY: %w", err)
			}
		}

		if err := binary.Read(r, binary.LittleEndian, &layer.Rotation); err != nil {
			return fmt.Errorf("failed to read rotation: %w", err)
		}

		if err := binary.Read(r, binary.LittleEndian, &layer.SpriteType); err != nil {
			return fmt.Errorf("failed to read sprite type: %w", err)
		}

		// Width/Height in v2.5+
		if version >= Version25 {
			if err := binary.Read(r, binary.LittleEndian, &layer.Width); err != nil {
				return fmt.Errorf("failed to read width: %w", err)
			}

			if err := binary.Read(r, binary.LittleEndian, &layer.Height); err != nil {
				return fmt.Errorf("failed to read height: %w", err)
			}
		}
	}

	return nil
}

// readSoundFiles reads the sound file list (v2.1+)
func (a *Animation) readSoundFiles(r *bytes.Reader) error {
	var soundCount int32
	if err := binary.Read(r, binary.LittleEndian, &soundCount); err != nil {
		return err
	}

	a.SoundFiles = make([]string, soundCount)

	for i := range a.SoundFiles {
		// Sound filenames are 40 bytes, null-terminated
		buf := make([]byte, 40)
		if _, err := r.Read(buf); err != nil {
			return err
		}

		// Find null terminator
		for j, b := range buf {
			if b == 0 {
				buf = buf[:j]
				break
			}
		}

		a.SoundFiles[i] = string(buf)
	}

	return nil
}

// readAnimationSpeeds reads animation speeds for all actions (v2.2+)
func (a *Animation) readAnimationSpeeds(r *bytes.Reader) error {
	for i := range a.Actions {
		var speed float32
		if err := binary.Read(r, binary.LittleEndian, &speed); err != nil {
			// If we can't read all speeds, use defaults
			return err
		}
		a.Actions[i].AnimationSpeed = speed
	}

	return nil
}
