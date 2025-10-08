package str

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// createTestSTR creates a minimal valid STR file for testing
func createTestSTR() []byte {
	buf := new(bytes.Buffer)

	// Header
	buf.Write([]byte("STRM"))                                 // Magic
	binary.Write(buf, binary.LittleEndian, uint32(Version14)) // Version
	binary.Write(buf, binary.LittleEndian, [2]byte{0, 0})     // Reserved

	// Effect data
	binary.Write(buf, binary.LittleEndian, uint32(30))  // FPS
	binary.Write(buf, binary.LittleEndian, uint32(100)) // MaxKey
	binary.Write(buf, binary.LittleEndian, uint32(1))   // Layer count

	// Reserved
	reserved := make([]byte, 16)
	buf.Write(reserved)

	// Layer 0
	binary.Write(buf, binary.LittleEndian, uint32(1)) // Texture count

	// Texture 0
	textureName := "test.bmp"
	binary.Write(buf, binary.LittleEndian, uint32(len(textureName)))
	buf.WriteString(textureName)

	// KeyFrame count
	binary.Write(buf, binary.LittleEndian, uint32(2)) // 2 keyframes

	// KeyFrame 0
	writeTestKeyFrame(buf, 0)

	// KeyFrame 1
	writeTestKeyFrame(buf, 10)

	return buf.Bytes()
}

func writeTestKeyFrame(buf *bytes.Buffer, frame uint32) {
	binary.Write(buf, binary.LittleEndian, frame)                                          // Frame
	binary.Write(buf, binary.LittleEndian, uint32(1))                                      // Type
	binary.Write(buf, binary.LittleEndian, [2]float32{0.0, 0.0})                           // Position
	binary.Write(buf, binary.LittleEndian, [8]float32{0, 0, 1, 0, 1, 1, 0, 1})             // UV
	binary.Write(buf, binary.LittleEndian, [8]float32{-50, -50, 50, -50, 50, 50, -50, 50}) // XY
	binary.Write(buf, binary.LittleEndian, float32(0))                                     // TexID
	binary.Write(buf, binary.LittleEndian, uint32(0))                                      // AnimType
	binary.Write(buf, binary.LittleEndian, float32(0))                                     // AnimDelay
	binary.Write(buf, binary.LittleEndian, float32(0))                                     // Angle
	binary.Write(buf, binary.LittleEndian, [4]float32{1, 1, 1, 1})                         // Color (RGBA)
	binary.Write(buf, binary.LittleEndian, uint32(5))                                      // SrcAlpha
	binary.Write(buf, binary.LittleEndian, uint32(6))                                      // DestAlpha
	binary.Write(buf, binary.LittleEndian, uint32(0))                                      // MTPreset
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{
			name:    "valid STR file",
			data:    createTestSTR(),
			wantErr: false,
		},
		{
			name:    "empty data",
			data:    []byte{},
			wantErr: true,
		},
		{
			name:    "invalid magic",
			data:    []byte("XXXX" + string(make([]byte, 100))),
			wantErr: true,
		},
		{
			name:    "too short",
			data:    []byte("STRM"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			effect, err := Decode(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Decode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && effect == nil {
				t.Error("Decode() returned nil effect without error")
			}
		})
	}
}

func TestHeader_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		magic [4]byte
		want  bool
	}{
		{
			name:  "valid magic 'STRM'",
			magic: [4]byte{'S', 'T', 'R', 'M'},
			want:  true,
		},
		{
			name:  "invalid magic",
			magic: [4]byte{'X', 'X', 'X', 'X'},
			want:  false,
		},
		{
			name:  "empty magic",
			magic: [4]byte{0, 0, 0, 0},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Header{Magic: tt.magic}
			if got := h.IsValid(); got != tt.want {
				t.Errorf("Header.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEffect_Fields(t *testing.T) {
	data := createTestSTR()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	if effect.FPS != 30 {
		t.Errorf("FPS = %d, want 30", effect.FPS)
	}

	if effect.MaxKey != 100 {
		t.Errorf("MaxKey = %d, want 100", effect.MaxKey)
	}

	if len(effect.Layers) != 1 {
		t.Errorf("Layer count = %d, want 1", len(effect.Layers))
	}

	if !effect.Header.IsValid() {
		t.Error("Header should be valid")
	}

	if effect.Header.Version != Version14 {
		t.Errorf("Version = 0x%X, want 0x%X", effect.Header.Version, Version14)
	}
}

func TestLayer_Fields(t *testing.T) {
	data := createTestSTR()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	layer := effect.Layers[0]

	if layer.TextureCount != 1 {
		t.Errorf("TextureCount = %d, want 1", layer.TextureCount)
	}

	if len(layer.Textures) != 1 {
		t.Errorf("Textures length = %d, want 1", len(layer.Textures))
	}

	if layer.Textures[0] != "test.bmp" {
		t.Errorf("Texture[0] = %s, want test.bmp", layer.Textures[0])
	}

	if layer.KeyFrameCount != 2 {
		t.Errorf("KeyFrameCount = %d, want 2", layer.KeyFrameCount)
	}

	if len(layer.KeyFrames) != 2 {
		t.Errorf("KeyFrames length = %d, want 2", len(layer.KeyFrames))
	}
}

func TestKeyFrame_Fields(t *testing.T) {
	data := createTestSTR()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	kf := effect.Layers[0].KeyFrames[0]

	if kf.Frame != 0 {
		t.Errorf("Frame = %d, want 0", kf.Frame)
	}

	if kf.Type != 1 {
		t.Errorf("Type = %d, want 1", kf.Type)
	}

	if kf.SrcAlpha != 5 {
		t.Errorf("SrcAlpha = %d, want 5", kf.SrcAlpha)
	}

	if kf.DestAlpha != 6 {
		t.Errorf("DestAlpha = %d, want 6", kf.DestAlpha)
	}

	// Check second keyframe has different frame number
	kf2 := effect.Layers[0].KeyFrames[1]
	if kf2.Frame != 10 {
		t.Errorf("KeyFrame[1].Frame = %d, want 10", kf2.Frame)
	}
}

func TestEffect_LayerCount(t *testing.T) {
	data := createTestSTR()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	if got := effect.LayerCount(); got != 1 {
		t.Errorf("LayerCount() = %d, want 1", got)
	}
}

func TestEffect_Duration(t *testing.T) {
	data := createTestSTR()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	// FPS = 30, MaxKey = 100
	// Duration = 100 / 30 = 3.333...
	expectedDuration := 100.0 / 30.0

	if got := effect.Duration(); got < expectedDuration-0.01 || got > expectedDuration+0.01 {
		t.Errorf("Duration() = %f, want ~%f", got, expectedDuration)
	}

	// Test zero FPS
	effect.FPS = 0
	if got := effect.Duration(); got != 0 {
		t.Errorf("Duration() with FPS=0 = %f, want 0", got)
	}
}

func TestDecode_MultipleLayersAndTextures(t *testing.T) {
	buf := new(bytes.Buffer)

	// Header
	buf.Write([]byte("STRM"))
	binary.Write(buf, binary.LittleEndian, uint32(Version14))
	binary.Write(buf, binary.LittleEndian, [2]byte{0, 0})

	// Effect data
	binary.Write(buf, binary.LittleEndian, uint32(60))  // FPS
	binary.Write(buf, binary.LittleEndian, uint32(200)) // MaxKey
	binary.Write(buf, binary.LittleEndian, uint32(2))   // 2 layers

	// Reserved
	reserved := make([]byte, 16)
	buf.Write(reserved)

	// Layer 0 - 2 textures, 1 keyframe
	binary.Write(buf, binary.LittleEndian, uint32(2)) // Texture count
	tex1 := "tex1.bmp"
	binary.Write(buf, binary.LittleEndian, uint32(len(tex1)))
	buf.WriteString(tex1)
	tex2 := "tex2.bmp"
	binary.Write(buf, binary.LittleEndian, uint32(len(tex2)))
	buf.WriteString(tex2)
	binary.Write(buf, binary.LittleEndian, uint32(1)) // KeyFrame count
	writeTestKeyFrame(buf, 0)

	// Layer 1 - 1 texture, 2 keyframes
	binary.Write(buf, binary.LittleEndian, uint32(1)) // Texture count
	tex3 := "tex3.bmp"
	binary.Write(buf, binary.LittleEndian, uint32(len(tex3)))
	buf.WriteString(tex3)
	binary.Write(buf, binary.LittleEndian, uint32(2)) // KeyFrame count
	writeTestKeyFrame(buf, 0)
	writeTestKeyFrame(buf, 5)

	data := buf.Bytes()
	effect, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	if effect.LayerCount() != 2 {
		t.Errorf("LayerCount() = %d, want 2", effect.LayerCount())
	}

	// Check layer 0
	if len(effect.Layers[0].Textures) != 2 {
		t.Errorf("Layer[0].Textures length = %d, want 2", len(effect.Layers[0].Textures))
	}

	if effect.Layers[0].Textures[0] != "tex1.bmp" {
		t.Errorf("Layer[0].Textures[0] = %s, want tex1.bmp", effect.Layers[0].Textures[0])
	}

	if len(effect.Layers[0].KeyFrames) != 1 {
		t.Errorf("Layer[0].KeyFrames length = %d, want 1", len(effect.Layers[0].KeyFrames))
	}

	// Check layer 1
	if len(effect.Layers[1].Textures) != 1 {
		t.Errorf("Layer[1].Textures length = %d, want 1", len(effect.Layers[1].Textures))
	}

	if len(effect.Layers[1].KeyFrames) != 2 {
		t.Errorf("Layer[1].KeyFrames length = %d, want 2", len(effect.Layers[1].KeyFrames))
	}
}
