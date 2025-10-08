package pal

import (
	"bytes"
	"image/color"
	"testing"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{
			name:    "valid palette",
			data:    make([]byte, PaletteDataSize),
			wantErr: false,
		},
		{
			name:    "invalid size - too small",
			data:    make([]byte, 512),
			wantErr: true,
		},
		{
			name:    "invalid size - too large",
			data:    make([]byte, 2048),
			wantErr: true,
		},
		{
			name:    "empty data",
			data:    []byte{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Decode(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Decode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && p == nil {
				t.Error("Decode() returned nil palette without error")
			}
		})
	}
}

func TestDecode_AlphaValues(t *testing.T) {
	data := make([]byte, PaletteDataSize)
	// Fill with test data
	for i := 0; i < PaletteDataSize; i++ {
		data[i] = byte(i % 256)
	}

	p, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	// Check that index 0 is transparent
	if p.Data[3] != 0 {
		t.Errorf("Index 0 alpha should be 0 (transparent), got %d", p.Data[3])
	}

	// Check that other indices are opaque
	for i := 1; i < PaletteSize; i++ {
		alpha := p.Data[4*i+3]
		if alpha != 255 {
			t.Errorf("Index %d alpha should be 255 (opaque), got %d", i, alpha)
		}
	}
}

func TestNewPalette(t *testing.T) {
	p := NewPalette()

	if p == nil {
		t.Fatal("NewPalette() returned nil")
	}

	if len(p.Data) != PaletteDataSize {
		t.Errorf("NewPalette() data size = %d, want %d", len(p.Data), PaletteDataSize)
	}

	// Check that index 0 is transparent
	if p.Data[3] != 0 {
		t.Errorf("Index 0 alpha should be 0 (transparent), got %d", p.Data[3])
	}

	// Check that other indices are opaque
	for i := 1; i < PaletteSize; i++ {
		alpha := p.Data[4*i+3]
		if alpha != 255 {
			t.Errorf("Index %d alpha should be 255 (opaque), got %d", i, alpha)
		}
	}
}

func TestEncode(t *testing.T) {
	original := make([]byte, PaletteDataSize)
	for i := 0; i < PaletteDataSize; i++ {
		original[i] = byte(i % 256)
	}

	p, err := Decode(original)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	encoded := p.Encode()

	if len(encoded) != PaletteDataSize {
		t.Errorf("Encode() size = %d, want %d", len(encoded), PaletteDataSize)
	}

	// Data should match (except alpha values which are fixed by Decode)
	expectedData := make([]byte, PaletteDataSize)
	copy(expectedData, original)
	// Fix alpha values like Decode does
	for i := 0; i < PaletteSize; i++ {
		expectedData[4*i+3] = 255
	}
	expectedData[3] = 0

	if !bytes.Equal(encoded, expectedData) {
		t.Error("Encode() data doesn't match expected")
	}
}

func TestGetColor(t *testing.T) {
	p := NewPalette()
	p.Data[4] = 255 // R
	p.Data[5] = 128 // G
	p.Data[6] = 64  // B
	p.Data[7] = 255 // A

	tests := []struct {
		name    string
		index   int
		want    color.RGBA
		wantErr bool
	}{
		{
			name:    "valid index 0",
			index:   0,
			want:    color.RGBA{R: 0, G: 0, B: 0, A: 0}, // Transparent
			wantErr: false,
		},
		{
			name:    "valid index 1",
			index:   1,
			want:    color.RGBA{R: 255, G: 128, B: 64, A: 255},
			wantErr: false,
		},
		{
			name:    "valid index 255",
			index:   255,
			want:    color.RGBA{R: 0, G: 0, B: 0, A: 255},
			wantErr: false,
		},
		{
			name:    "invalid negative index",
			index:   -1,
			wantErr: true,
		},
		{
			name:    "invalid large index",
			index:   256,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := p.GetColor(tt.index)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetColor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("GetColor() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSetColor(t *testing.T) {
	p := NewPalette()

	tests := []struct {
		name    string
		index   int
		color   color.RGBA
		wantErr bool
	}{
		{
			name:    "valid index 0",
			index:   0,
			color:   color.RGBA{R: 255, G: 0, B: 0, A: 128},
			wantErr: false,
		},
		{
			name:    "valid index 127",
			index:   127,
			color:   color.RGBA{R: 100, G: 150, B: 200, A: 255},
			wantErr: false,
		},
		{
			name:    "valid index 255",
			index:   255,
			color:   color.RGBA{R: 255, G: 255, B: 255, A: 255},
			wantErr: false,
		},
		{
			name:    "invalid negative index",
			index:   -1,
			color:   color.RGBA{},
			wantErr: true,
		},
		{
			name:    "invalid large index",
			index:   256,
			color:   color.RGBA{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.SetColor(tt.index, tt.color)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetColor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				got, err := p.GetColor(tt.index)
				if err != nil {
					t.Fatalf("GetColor() failed after SetColor(): %v", err)
				}
				if got != tt.color {
					t.Errorf("After SetColor(), GetColor() = %+v, want %+v", got, tt.color)
				}
			}
		})
	}
}

func TestGetColorPalette(t *testing.T) {
	p := NewPalette()
	p.SetColor(1, color.RGBA{R: 255, G: 128, B: 64, A: 255})
	p.SetColor(127, color.RGBA{R: 100, G: 150, B: 200, A: 255})

	goPalette := p.GetColorPalette()

	if len(goPalette) != PaletteSize {
		t.Errorf("GetColorPalette() length = %d, want %d", len(goPalette), PaletteSize)
	}

	// Check index 0 (transparent)
	c0 := goPalette[0].(color.RGBA)
	if c0.A != 0 {
		t.Errorf("Index 0 should be transparent, got alpha %d", c0.A)
	}

	// Check index 1
	c1 := goPalette[1].(color.RGBA)
	want1 := color.RGBA{R: 255, G: 128, B: 64, A: 255}
	if c1 != want1 {
		t.Errorf("Index 1 color = %+v, want %+v", c1, want1)
	}

	// Check index 127
	c127 := goPalette[127].(color.RGBA)
	want127 := color.RGBA{R: 100, G: 150, B: 200, A: 255}
	if c127 != want127 {
		t.Errorf("Index 127 color = %+v, want %+v", c127, want127)
	}
}

func TestFromColorPalette(t *testing.T) {
	goPalette := color.Palette{
		color.RGBA{R: 0, G: 0, B: 0, A: 0},     // Index 0
		color.RGBA{R: 255, G: 0, B: 0, A: 255}, // Index 1
		color.RGBA{R: 0, G: 255, B: 0, A: 255}, // Index 2
		color.RGBA{R: 0, G: 0, B: 255, A: 255}, // Index 3
	}

	p := FromColorPalette(goPalette)

	if p == nil {
		t.Fatal("FromColorPalette() returned nil")
	}

	// Check that colors match
	for i := 0; i < len(goPalette); i++ {
		got, err := p.GetColor(i)
		if err != nil {
			t.Fatalf("GetColor(%d) failed: %v", i, err)
		}

		want := goPalette[i].(color.RGBA)
		if got != want {
			t.Errorf("Color at index %d = %+v, want %+v", i, got, want)
		}
	}
}

func TestFromColorPalette_TooFewColors(t *testing.T) {
	goPalette := color.Palette{
		color.RGBA{R: 255, G: 0, B: 0, A: 255},
		color.RGBA{R: 0, G: 255, B: 0, A: 255},
	}

	p := FromColorPalette(goPalette)

	if p == nil {
		t.Fatal("FromColorPalette() returned nil")
	}

	// First 2 colors should match
	for i := 0; i < len(goPalette); i++ {
		got, _ := p.GetColor(i)
		want := goPalette[i].(color.RGBA)
		if got != want {
			t.Errorf("Color at index %d = %+v, want %+v", i, got, want)
		}
	}

	// Remaining colors should be default (black opaque or transparent at 0)
	for i := len(goPalette); i < PaletteSize; i++ {
		got, _ := p.GetColor(i)
		expectedAlpha := uint8(255)
		if i == 0 {
			expectedAlpha = 0
		}
		if got.R != 0 || got.G != 0 || got.B != 0 || got.A != expectedAlpha {
			t.Errorf("Color at index %d should be default, got %+v", i, got)
		}
	}
}

func TestFromColorPalette_TooManyColors(t *testing.T) {
	goPalette := make(color.Palette, 300)
	for i := 0; i < 300; i++ {
		goPalette[i] = color.RGBA{R: uint8(i % 256), G: 0, B: 0, A: 255}
	}

	p := FromColorPalette(goPalette)

	if p == nil {
		t.Fatal("FromColorPalette() returned nil")
	}

	// Only first 256 colors should be copied
	for i := 0; i < PaletteSize; i++ {
		got, _ := p.GetColor(i)
		want := goPalette[i].(color.RGBA)
		if got != want {
			t.Errorf("Color at index %d = %+v, want %+v", i, got, want)
		}
	}
}

func TestClone(t *testing.T) {
	original := NewPalette()
	original.SetColor(1, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	original.SetColor(127, color.RGBA{R: 0, G: 255, B: 0, A: 255})

	clone := original.Clone()

	// Check that data is copied
	if !bytes.Equal(original.Data, clone.Data) {
		t.Error("Clone() data doesn't match original")
	}

	// Modify clone
	clone.SetColor(1, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	// Original should be unchanged
	origColor, _ := original.GetColor(1)
	cloneColor, _ := clone.GetColor(1)

	if origColor == cloneColor {
		t.Error("Modifying clone affected original palette")
	}

	wantOrig := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	if origColor != wantOrig {
		t.Errorf("Original color = %+v, want %+v", origColor, wantOrig)
	}

	wantClone := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	if cloneColor != wantClone {
		t.Errorf("Clone color = %+v, want %+v", cloneColor, wantClone)
	}
}

func TestRoundTrip(t *testing.T) {
	// Create palette with test data
	original := NewPalette()
	for i := 0; i < PaletteSize; i++ {
		c := color.RGBA{
			R: uint8(i % 256),
			G: uint8((i * 2) % 256),
			B: uint8((i * 3) % 256),
			A: 255,
		}
		if i == 0 {
			c.A = 0 // Index 0 is transparent
		}
		original.SetColor(i, c)
	}

	// Encode
	data := original.Encode()

	// Decode
	decoded, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	// Compare all colors
	for i := 0; i < PaletteSize; i++ {
		origColor, _ := original.GetColor(i)
		decodedColor, _ := decoded.GetColor(i)

		if origColor != decodedColor {
			t.Errorf("Color at index %d: original = %+v, decoded = %+v", i, origColor, decodedColor)
		}
	}
}
