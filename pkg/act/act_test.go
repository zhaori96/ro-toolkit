package act

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

func TestHeader_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		header Header
		want   bool
	}{
		{
			name:   "valid magic",
			header: Header{Magic: [2]byte{'A', 'C'}},
			want:   true,
		},
		{
			name:   "invalid magic",
			header: Header{Magic: [2]byte{'X', 'Y'}},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.header.IsValid(); got != tt.want {
				t.Errorf("Header.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHeader_GetVersion(t *testing.T) {
	tests := []struct {
		name         string
		majorVersion uint8
		minorVersion uint8
		want         Version
	}{
		{"version 2.0", 2, 0, Version20},
		{"version 2.1", 2, 1, Version21},
		{"version 2.2", 2, 2, Version22},
		{"version 2.3", 2, 3, Version23},
		{"version 2.4", 2, 4, Version24},
		{"version 2.5", 2, 5, Version25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Header{
				MajorVersion: tt.majorVersion,
				MinorVersion: tt.minorVersion,
			}
			if got := h.GetVersion(); got != tt.want {
				t.Errorf("Header.GetVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHeader_IsSupportedVersion(t *testing.T) {
	tests := []struct {
		name         string
		majorVersion uint8
		minorVersion uint8
		want         bool
	}{
		{"version 1.0", 1, 0, false},
		{"version 2.0", 2, 0, true},
		{"version 2.5", 2, 5, true},
		{"version 2.6", 2, 6, false},
		{"version 3.0", 3, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Header{
				MajorVersion: tt.majorVersion,
				MinorVersion: tt.minorVersion,
			}
			if got := h.IsSupportedVersion(); got != tt.want {
				t.Errorf("Header.IsSupportedVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecode_InvalidMagic(t *testing.T) {
	data := []byte{'X', 'Y', 0, 2, 0, 0}
	_, err := Decode(data)
	if err == nil {
		t.Error("Decode() expected error for invalid magic, got nil")
	}
}

func TestDecode_Version20_NoActions(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(0))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(0)) // ActionCount

	// Pad to 16 bytes (header size)
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if anim.ActionCount() != 0 {
		t.Errorf("ActionCount() = %d, want 0", anim.ActionCount())
	}
}

func TestDecode_Version25_OneActionOneFrame(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(5))  // MinorVersion (2.5)
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // ActionCount (1 action)

	// Pad to 16 bytes (header size)
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	// Write action
	binary.Write(buf, binary.LittleEndian, int32(1)) // FrameCount (1 frame)

	// Write frame
	// 32 reserved bytes
	reserved := make([]byte, 32)
	buf.Write(reserved)

	// Layer count
	binary.Write(buf, binary.LittleEndian, int32(1)) // 1 layer

	// Write layer (v2.5)
	binary.Write(buf, binary.LittleEndian, int32(10))                 // OffsetX
	binary.Write(buf, binary.LittleEndian, int32(20))                 // OffsetY
	binary.Write(buf, binary.LittleEndian, int32(0))                  // SpriteIndex
	binary.Write(buf, binary.LittleEndian, int32(0))                  // Mirror (false)
	binary.Write(buf, binary.LittleEndian, uint8(255))                // Color.R
	binary.Write(buf, binary.LittleEndian, uint8(255))                // Color.G
	binary.Write(buf, binary.LittleEndian, uint8(255))                // Color.B
	binary.Write(buf, binary.LittleEndian, uint8(255))                // Color.A
	binary.Write(buf, binary.LittleEndian, float32(1.0))              // ScaleX
	binary.Write(buf, binary.LittleEndian, float32(1.0))              // ScaleY
	binary.Write(buf, binary.LittleEndian, int32(0))                  // Rotation
	binary.Write(buf, binary.LittleEndian, int32(SpriteTypeIndexed8)) // SpriteType
	binary.Write(buf, binary.LittleEndian, int32(64))                 // Width
	binary.Write(buf, binary.LittleEndian, int32(64))                 // Height

	// Sound ID (v2.0+)
	binary.Write(buf, binary.LittleEndian, int32(-1)) // No sound

	// Anchors (v2.3+)
	binary.Write(buf, binary.LittleEndian, int32(0)) // AnchorCount

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if anim.ActionCount() != 1 {
		t.Errorf("ActionCount() = %d, want 1", anim.ActionCount())
	}

	action := anim.Actions[0]
	if len(action.Frames) != 1 {
		t.Errorf("Action.Frames length = %d, want 1", len(action.Frames))
	}

	frame := action.Frames[0]
	if len(frame.Layers) != 1 {
		t.Errorf("Frame.Layers length = %d, want 1", len(frame.Layers))
	}

	layer := frame.Layers[0]
	if layer.OffsetX != 10 || layer.OffsetY != 20 {
		t.Errorf("Layer offsets = (%d, %d), want (10, 20)", layer.OffsetX, layer.OffsetY)
	}

	if layer.Width != 64 || layer.Height != 64 {
		t.Errorf("Layer dimensions = %dx%d, want 64x64", layer.Width, layer.Height)
	}

	if layer.SpriteType != SpriteTypeIndexed8 {
		t.Errorf("Layer sprite type = %d, want %d", layer.SpriteType, SpriteTypeIndexed8)
	}
}

func TestDecode_Version20_TwoLayers(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(0))  // MinorVersion (2.0)
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // ActionCount

	// Pad to 16 bytes
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	// Write action with 1 frame
	binary.Write(buf, binary.LittleEndian, int32(1)) // FrameCount

	// Write frame
	reserved := make([]byte, 32)
	buf.Write(reserved)

	// 2 layers
	binary.Write(buf, binary.LittleEndian, int32(2))

	// Layer 1
	binary.Write(buf, binary.LittleEndian, int32(0))                // OffsetX
	binary.Write(buf, binary.LittleEndian, int32(0))                // OffsetY
	binary.Write(buf, binary.LittleEndian, int32(0))                // SpriteIndex
	binary.Write(buf, binary.LittleEndian, int32(0))                // Mirror
	binary.Write(buf, binary.LittleEndian, uint8(255))              // Color.R
	binary.Write(buf, binary.LittleEndian, uint8(0))                // Color.G
	binary.Write(buf, binary.LittleEndian, uint8(0))                // Color.B
	binary.Write(buf, binary.LittleEndian, uint8(255))              // Color.A
	binary.Write(buf, binary.LittleEndian, float32(1.5))            // ScaleX (also ScaleY in v2.0)
	binary.Write(buf, binary.LittleEndian, int32(45))               // Rotation
	binary.Write(buf, binary.LittleEndian, int32(SpriteTypeBgra32)) // SpriteType

	// Layer 2
	binary.Write(buf, binary.LittleEndian, int32(10))                 // OffsetX
	binary.Write(buf, binary.LittleEndian, int32(20))                 // OffsetY
	binary.Write(buf, binary.LittleEndian, int32(1))                  // SpriteIndex
	binary.Write(buf, binary.LittleEndian, int32(1))                  // Mirror (true)
	binary.Write(buf, binary.LittleEndian, uint8(0))                  // Color.R
	binary.Write(buf, binary.LittleEndian, uint8(255))                // Color.G
	binary.Write(buf, binary.LittleEndian, uint8(0))                  // Color.B
	binary.Write(buf, binary.LittleEndian, uint8(128))                // Color.A
	binary.Write(buf, binary.LittleEndian, float32(2.0))              // ScaleX
	binary.Write(buf, binary.LittleEndian, int32(90))                 // Rotation
	binary.Write(buf, binary.LittleEndian, int32(SpriteTypeIndexed8)) // SpriteType

	// Sound ID (v2.0+)
	binary.Write(buf, binary.LittleEndian, int32(5)) // Sound ID 5

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	frame := anim.Actions[0].Frames[0]
	if len(frame.Layers) != 2 {
		t.Fatalf("Frame.Layers length = %d, want 2", len(frame.Layers))
	}

	// Check layer 1
	layer1 := frame.Layers[0]
	if layer1.Color.R != 255 || layer1.Color.G != 0 || layer1.Color.B != 0 {
		t.Errorf("Layer1 color = (%d,%d,%d), want (255,0,0)",
			layer1.Color.R, layer1.Color.G, layer1.Color.B)
	}

	if layer1.ScaleX != 1.5 || layer1.ScaleY != 1.5 {
		t.Errorf("Layer1 scale = (%.1f, %.1f), want (1.5, 1.5)",
			layer1.ScaleX, layer1.ScaleY)
	}

	if layer1.Rotation != 45 {
		t.Errorf("Layer1 rotation = %d, want 45", layer1.Rotation)
	}

	// Check layer 2
	layer2 := frame.Layers[1]
	if !layer2.Mirror {
		t.Error("Layer2 mirror = false, want true")
	}

	if layer2.ScaleX != 2.0 {
		t.Errorf("Layer2 scale = %.1f, want 2.0", layer2.ScaleX)
	}

	// Check sound ID
	if frame.SoundID != 5 {
		t.Errorf("Frame sound ID = %d, want 5", frame.SoundID)
	}
}

func TestDecode_Version22_WithAnimationSpeed(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header (v2.2)
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MinorVersion (2.2)
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(2)) // ActionCount (2 actions)

	// Pad to 16 bytes
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	// Action 1 with 1 frame, no layers
	binary.Write(buf, binary.LittleEndian, int32(1))
	reserved := make([]byte, 32)
	buf.Write(reserved)
	binary.Write(buf, binary.LittleEndian, int32(0))  // No layers
	binary.Write(buf, binary.LittleEndian, int32(-1)) // No sound

	// Action 2 with 1 frame, no layers
	binary.Write(buf, binary.LittleEndian, int32(1))
	buf.Write(reserved)
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(-1))

	// Sound files (v2.1+) - required before animation speeds
	binary.Write(buf, binary.LittleEndian, int32(0)) // No sound files

	// Animation speeds (v2.2+)
	binary.Write(buf, binary.LittleEndian, float32(4.0)) // Action 1 speed
	binary.Write(buf, binary.LittleEndian, float32(8.5)) // Action 2 speed

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if len(anim.Actions) != 2 {
		t.Fatalf("Expected 2 actions, got %d", len(anim.Actions))
	}

	if anim.Actions[0].AnimationSpeed != 4.0 {
		t.Errorf("Action 0 speed = %.1f, want 4.0", anim.Actions[0].AnimationSpeed)
	}

	if anim.Actions[1].AnimationSpeed != 8.5 {
		t.Errorf("Action 1 speed = %.1f, want 8.5", anim.Actions[1].AnimationSpeed)
	}
}

func TestDecode_Version21_WithSoundFiles(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header (v2.1)
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(1))  // MinorVersion (2.1)
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // ActionCount

	// Pad to 16 bytes
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	// Action with 1 frame, no layers
	binary.Write(buf, binary.LittleEndian, int32(1))
	reserved := make([]byte, 32)
	buf.Write(reserved)
	binary.Write(buf, binary.LittleEndian, int32(0))  // No layers
	binary.Write(buf, binary.LittleEndian, int32(-1)) // No sound

	// Sound files (v2.1+)
	binary.Write(buf, binary.LittleEndian, int32(2)) // 2 sound files

	// Sound file 1: "hit.wav" (40 bytes, null-terminated)
	soundName1 := make([]byte, 40)
	copy(soundName1, "hit.wav")
	buf.Write(soundName1)

	// Sound file 2: "walk.wav"
	soundName2 := make([]byte, 40)
	copy(soundName2, "walk.wav")
	buf.Write(soundName2)

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if len(anim.SoundFiles) != 2 {
		t.Fatalf("Expected 2 sound files, got %d", len(anim.SoundFiles))
	}

	if anim.SoundFiles[0] != "hit.wav" {
		t.Errorf("Sound file 0 = %q, want %q", anim.SoundFiles[0], "hit.wav")
	}

	if anim.SoundFiles[1] != "walk.wav" {
		t.Errorf("Sound file 1 = %q, want %q", anim.SoundFiles[1], "walk.wav")
	}
}

func TestDecode_Version23_WithAnchors(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header (v2.3)
	buf.Write([]byte{'A', 'C'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(3))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // ActionCount

	// Pad to 16 bytes
	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	// Action with 1 frame
	binary.Write(buf, binary.LittleEndian, int32(1))

	// Frame
	reserved := make([]byte, 32)
	buf.Write(reserved)

	// No layers
	binary.Write(buf, binary.LittleEndian, int32(0))

	// Sound ID
	binary.Write(buf, binary.LittleEndian, int32(-1))

	// 2 anchors
	binary.Write(buf, binary.LittleEndian, int32(2))

	// Anchor 1
	anchor1Unknown := [4]byte{0, 0, 0, 0}
	buf.Write(anchor1Unknown[:])
	binary.Write(buf, binary.LittleEndian, int32(5))  // OffsetX
	binary.Write(buf, binary.LittleEndian, int32(10)) // OffsetY
	binary.Write(buf, binary.LittleEndian, int32(0))  // Other

	// Anchor 2
	buf.Write(anchor1Unknown[:])
	binary.Write(buf, binary.LittleEndian, int32(-5))  // OffsetX
	binary.Write(buf, binary.LittleEndian, int32(-10)) // OffsetY
	binary.Write(buf, binary.LittleEndian, int32(1))   // Other

	anim, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	frame := anim.Actions[0].Frames[0]
	if len(frame.Anchors) != 2 {
		t.Fatalf("Frame.Anchors length = %d, want 2", len(frame.Anchors))
	}

	anchor1 := frame.Anchors[0]
	if anchor1.OffsetX != 5 || anchor1.OffsetY != 10 {
		t.Errorf("Anchor1 offset = (%d, %d), want (5, 10)",
			anchor1.OffsetX, anchor1.OffsetY)
	}

	anchor2 := frame.Anchors[1]
	if anchor2.OffsetX != -5 || anchor2.OffsetY != -10 {
		t.Errorf("Anchor2 offset = (%d, %d), want (-5, -10)",
			anchor2.OffsetX, anchor2.OffsetY)
	}
}

// createTestSprite creates a simple sprite for testing
func createTestSprite() *spr.Sprite {
	buf := new(bytes.Buffer)

	// SPR header
	buf.Write([]byte{'S', 'P'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(1))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // IndexedCount
	binary.Write(buf, binary.LittleEndian, uint16(0)) // BgraCount

	// Indexed image (4x4)
	binary.Write(buf, binary.LittleEndian, uint16(4)) // Width
	binary.Write(buf, binary.LittleEndian, uint16(4)) // Height

	// RLE compressed data (all pixels = 0)
	buf.WriteByte(0)  // pixel 0
	buf.WriteByte(0)  // length 0 (means 1 pixel)
	buf.WriteByte(15) // skip 15 pixels (total 16 pixels = 4x4)
	buf.WriteByte(0)  // length 0

	// Palette (256 colors * 4 bytes RGBA)
	palette := make([]byte, 1024)
	// First color: red
	palette[0] = 255 // R
	palette[1] = 0   // G
	palette[2] = 0   // B
	palette[3] = 255 // A
	buf.Write(palette)

	sprite, _ := spr.Decode(buf.Bytes())
	return sprite
}

func TestRender_InvalidActionIndex(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{Frames: []Frame{{}}},
		},
	}
	sprite := createTestSprite()

	_, err := anim.Render(sprite, -1, 0)
	if err == nil {
		t.Error("Expected error for negative action index")
	}

	_, err = anim.Render(sprite, 99, 0)
	if err == nil {
		t.Error("Expected error for out of range action index")
	}
}

func TestRender_InvalidFrameIndex(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{Frames: []Frame{{}}},
		},
	}
	sprite := createTestSprite()

	_, err := anim.Render(sprite, 0, -1)
	if err == nil {
		t.Error("Expected error for negative frame index")
	}

	_, err = anim.Render(sprite, 0, 99)
	if err == nil {
		t.Error("Expected error for out of range frame index")
	}
}

func TestRender_EmptyFrame(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{Frames: []Frame{{Layers: []Layer{}}}},
		},
	}
	sprite := createTestSprite()

	img, err := anim.Render(sprite, 0, 0)
	if err != nil {
		t.Errorf("Render() unexpected error: %v", err)
	}

	if img == nil {
		t.Error("Render() returned nil image")
	}

	bounds := img.Bounds()
	if bounds.Dx() != 1 || bounds.Dy() != 1 {
		t.Errorf("Empty frame should return 1x1 image, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestRender_SingleLayer(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{
						Layers: []Layer{
							{
								OffsetX:     0,
								OffsetY:     0,
								SpriteIndex: 0,
								Mirror:      false,
								Color:       Color{R: 255, G: 255, B: 255, A: 255},
								ScaleX:      1.0,
								ScaleY:      1.0,
								Rotation:    0,
								SpriteType:  SpriteTypeIndexed8,
								Width:       4,
								Height:      4,
							},
						},
					},
				},
			},
		},
	}
	sprite := createTestSprite()

	img, err := anim.Render(sprite, 0, 0)
	if err != nil {
		t.Errorf("Render() unexpected error: %v", err)
	}

	if img == nil {
		t.Error("Render() returned nil image")
	}

	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Errorf("Rendered image has invalid size: %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestRender_MultipleLayers(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{
						Layers: []Layer{
							{
								OffsetX:     -10,
								OffsetY:     -10,
								SpriteIndex: 0,
								Mirror:      false,
								Color:       Color{R: 255, G: 0, B: 0, A: 255},
								ScaleX:      1.0,
								ScaleY:      1.0,
								SpriteType:  SpriteTypeIndexed8,
								Width:       4,
								Height:      4,
							},
							{
								OffsetX:     10,
								OffsetY:     10,
								SpriteIndex: 0,
								Mirror:      true,
								Color:       Color{R: 0, G: 255, B: 0, A: 128},
								ScaleX:      2.0,
								ScaleY:      2.0,
								SpriteType:  SpriteTypeIndexed8,
								Width:       4,
								Height:      4,
							},
						},
					},
				},
			},
		},
	}
	sprite := createTestSprite()

	img, err := anim.Render(sprite, 0, 0)
	if err != nil {
		t.Errorf("Render() unexpected error: %v", err)
	}

	if img == nil {
		t.Error("Render() returned nil image")
	}
}

func TestRender_InvalidSpriteIndex(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{
						Layers: []Layer{
							{
								SpriteIndex: 999, // Invalid index
								Width:       4,
								Height:      4,
							},
						},
					},
				},
			},
		},
	}
	sprite := createTestSprite()

	// Should not error, but skip invalid layer
	img, err := anim.Render(sprite, 0, 0)
	if err != nil {
		t.Errorf("Render() unexpected error: %v", err)
	}

	if img == nil {
		t.Error("Render() should return image even with invalid layers")
	}
}

func TestRender_WithScaleAndMirror(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{
						Layers: []Layer{
							{
								OffsetX:     0,
								OffsetY:     0,
								SpriteIndex: 0,
								Mirror:      true,
								ScaleX:      2.5,
								ScaleY:      1.5,
								Color:       Color{R: 255, G: 255, B: 255, A: 255},
								SpriteType:  SpriteTypeIndexed8,
								Width:       4,
								Height:      4,
							},
						},
					},
				},
			},
		},
	}
	sprite := createTestSprite()

	img, err := anim.Render(sprite, 0, 0)
	if err != nil {
		t.Errorf("Render() unexpected error: %v", err)
	}

	if img == nil {
		t.Error("Render() returned nil image")
	}
}

func BenchmarkDecode(b *testing.B) {
	// Create a minimal v2.5 ACT with 1 action, 1 frame, 1 layer
	buf := new(bytes.Buffer)

	buf.Write([]byte{'A', 'C'})
	binary.Write(buf, binary.LittleEndian, uint8(5))
	binary.Write(buf, binary.LittleEndian, uint8(2))
	binary.Write(buf, binary.LittleEndian, uint16(1))

	for buf.Len() < 16 {
		buf.WriteByte(0)
	}

	binary.Write(buf, binary.LittleEndian, int32(1))

	reserved := make([]byte, 32)
	buf.Write(reserved)

	binary.Write(buf, binary.LittleEndian, int32(1))

	// Layer data
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, uint8(255))
	binary.Write(buf, binary.LittleEndian, uint8(255))
	binary.Write(buf, binary.LittleEndian, uint8(255))
	binary.Write(buf, binary.LittleEndian, uint8(255))
	binary.Write(buf, binary.LittleEndian, float32(1.0))
	binary.Write(buf, binary.LittleEndian, float32(1.0))
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(0))
	binary.Write(buf, binary.LittleEndian, int32(64))
	binary.Write(buf, binary.LittleEndian, int32(64))

	binary.Write(buf, binary.LittleEndian, int32(-1))
	binary.Write(buf, binary.LittleEndian, int32(0))

	data := buf.Bytes()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Decode(data)
	}
}
