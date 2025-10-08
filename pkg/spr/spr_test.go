package spr

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
)

func TestHeader_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		header Header
		want   bool
	}{
		{
			name:   "valid magic",
			header: Header{Magic: [2]byte{'S', 'P'}},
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
		{"version 1.0", 1, 0, Version10},
		{"version 2.0", 2, 0, Version20},
		{"version 2.1", 2, 1, Version21},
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
		{"version 1.0", 1, 0, true},
		{"version 2.0", 2, 0, true},
		{"version 2.1", 2, 1, true},
		{"version 2.5", 2, 5, false},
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

func TestDecompressRLE(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		length   int
		expected []byte
	}{
		{
			name:     "simple literal",
			input:    []byte{1, 2, 3},
			length:   3,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "with skip",
			input:    []byte{1, 0, 2, 3},
			length:   5,
			expected: []byte{1, 0, 0, 3, 0},
		},
		{
			name:     "multiple skips",
			input:    []byte{5, 0, 3, 10, 0, 2},
			length:   8,
			expected: []byte{5, 0, 0, 0, 10, 0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decompressRLE(tt.input, tt.length)
			if !bytes.Equal(got, tt.expected) {
				t.Errorf("decompressRLE() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestProcessBgra32(t *testing.T) {
	// Create a 2x2 ABGR image (bottom-to-top)
	// Bottom row: red (255,0,0,255), green (0,255,0,255)
	// Top row: blue (0,0,255,255), white (255,255,255,255)
	input := []byte{
		// Bottom row (stored first in SPR)
		255, 0, 0, 255, // red in ABGR
		255, 0, 255, 0, // green in ABGR
		// Top row
		255, 255, 0, 0, // blue in ABGR
		255, 255, 255, 255, // white in ABGR
	}

	// Expected output: top-to-bottom, RGBA format
	expected := []byte{
		// Top row (should be first in output)
		0, 0, 255, 255, // blue in RGBA
		255, 255, 255, 255, // white in RGBA
		// Bottom row
		255, 0, 0, 255, // red in RGBA
		0, 255, 0, 255, // green in RGBA
	}

	got := processBgra32(2, 2, input)
	if !bytes.Equal(got, expected) {
		t.Errorf("processBgra32() mismatch\ngot:  %v\nwant: %v", got, expected)
	}
}

func TestDecode_InvalidMagic(t *testing.T) {
	data := []byte{'X', 'Y', 0, 1, 0, 0}
	_, err := Decode(data)
	if err == nil {
		t.Error("Decode() expected error for invalid magic, got nil")
	}
}

func TestDecode_Version10_NoImages(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'S', 'P'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(0))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(1))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(0)) // IndexedCount

	sprite, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if sprite.ImageCount() != 0 {
		t.Errorf("ImageCount() = %d, want 0", sprite.ImageCount())
	}
}

func TestDecode_Version21_WithIndexedImage(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'S', 'P'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(1))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(1)) // IndexedCount (1 image)
	binary.Write(buf, binary.LittleEndian, uint16(0)) // BgraCount

	// Write indexed image (2x2 pixels)
	binary.Write(buf, binary.LittleEndian, uint16(2)) // Width
	binary.Write(buf, binary.LittleEndian, uint16(2)) // Height

	// RLE encoded data: 4 pixels with values [1, 2, 3, 4]
	rleData := []byte{1, 2, 3, 4}
	binary.Write(buf, binary.LittleEndian, uint16(len(rleData))) // EncodedLength
	buf.Write(rleData)

	// Write palette (1024 bytes)
	palette := make([]byte, 1024)
	// Set some test colors
	palette[4+0] = 255 // Index 1: Red
	palette[4+1] = 0
	palette[4+2] = 0
	palette[4+3] = 255
	buf.Write(palette)

	sprite, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if sprite.ImageCount() != 1 {
		t.Errorf("ImageCount() = %d, want 1", sprite.ImageCount())
	}

	if sprite.Images[0].Width != 2 || sprite.Images[0].Height != 2 {
		t.Errorf("Image dimensions = %dx%d, want 2x2", sprite.Images[0].Width, sprite.Images[0].Height)
	}

	if sprite.Images[0].Type != ImageTypeIndexed8 {
		t.Errorf("Image type = %d, want %d", sprite.Images[0].Type, ImageTypeIndexed8)
	}
}

func TestDecode_Version20_WithBgraImage(t *testing.T) {
	buf := new(bytes.Buffer)

	// Write header
	buf.Write([]byte{'S', 'P'})                       // Magic
	binary.Write(buf, binary.LittleEndian, uint8(0))  // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint8(2))  // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(0)) // IndexedCount
	binary.Write(buf, binary.LittleEndian, uint16(1)) // BgraCount (1 image)

	// Write BGRA image (2x2 pixels)
	binary.Write(buf, binary.LittleEndian, uint16(2)) // Width
	binary.Write(buf, binary.LittleEndian, uint16(2)) // Height

	// Write pixel data (ABGR format, bottom-to-top)
	// 2x2 = 4 pixels, 4 bytes each = 16 bytes
	pixelData := make([]byte, 16)
	// Bottom-left pixel: red
	pixelData[0] = 255 // A
	pixelData[1] = 0   // B
	pixelData[2] = 0   // G
	pixelData[3] = 255 // R
	// Fill rest with semi-transparent blue
	for i := 4; i < 16; i += 4 {
		pixelData[i] = 128   // A
		pixelData[i+1] = 255 // B
		pixelData[i+2] = 0   // G
		pixelData[i+3] = 0   // R
	}
	buf.Write(pixelData)

	sprite, err := Decode(buf.Bytes())
	if err != nil {
		t.Fatalf("Decode() unexpected error: %v", err)
	}

	if sprite.ImageCount() != 1 {
		t.Errorf("ImageCount() = %d, want 1", sprite.ImageCount())
	}

	if sprite.Images[0].Type != ImageTypeBgra32 {
		t.Errorf("Image type = %d, want %d", sprite.Images[0].Type, ImageTypeBgra32)
	}
}

func TestSprite_GetImage_OutOfRange(t *testing.T) {
	sprite := &Sprite{
		Images: make([]Image, 2),
	}

	_, err := sprite.GetImage(-1)
	if err == nil {
		t.Error("GetImage(-1) expected error, got nil")
	}

	_, err = sprite.GetImage(5)
	if err == nil {
		t.Error("GetImage(5) expected error for sprite with 2 images, got nil")
	}
}

func TestSprite_GetImage_Indexed8(t *testing.T) {
	sprite := &Sprite{
		Images: []Image{
			{
				Width:  2,
				Height: 2,
				Type:   ImageTypeIndexed8,
				Pixels: []byte{0, 1, 2, 3}, // 2x2 image
			},
		},
		Palette: make([]byte, 1024),
	}

	// Setup palette colors
	sprite.Palette[0] = 255 // Index 0: White R
	sprite.Palette[1] = 255 // G
	sprite.Palette[2] = 255 // B
	sprite.Palette[3] = 0   // A (transparent)

	sprite.Palette[4] = 255 // Index 1: Red
	sprite.Palette[5] = 0
	sprite.Palette[6] = 0
	sprite.Palette[7] = 255

	img, err := sprite.GetImage(0)
	if err != nil {
		t.Fatalf("GetImage(0) unexpected error: %v", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() != 2 || bounds.Dy() != 2 {
		t.Errorf("Image bounds = %v, want 2x2", bounds)
	}
}

func TestSprite_GetImage_Bgra32(t *testing.T) {
	sprite := &Sprite{
		Images: []Image{
			{
				Width:  2,
				Height: 2,
				Type:   ImageTypeBgra32,
				Pixels: []byte{ // Already processed (RGBA format)
					255, 0, 0, 255, // Red
					0, 255, 0, 255, // Green
					0, 0, 255, 255, // Blue
					255, 255, 255, 255, // White
				},
			},
		},
	}

	img, err := sprite.GetImage(0)
	if err != nil {
		t.Fatalf("GetImage(0) unexpected error: %v", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() != 2 || bounds.Dy() != 2 {
		t.Errorf("Image bounds = %v, want 2x2", bounds)
	}

	// Verify it's an RGBA image
	_, ok := img.(*image.RGBA)
	if !ok {
		t.Error("Expected *image.RGBA type")
	}
}

func TestSprite_ExportPNG(t *testing.T) {
	sprite := &Sprite{
		Images: []Image{
			{
				Width:  1,
				Height: 1,
				Type:   ImageTypeBgra32,
				Pixels: []byte{255, 0, 0, 255}, // Red pixel
			},
		},
	}

	buf := new(bytes.Buffer)
	err := sprite.ExportPNG(0, buf)
	if err != nil {
		t.Fatalf("ExportPNG() unexpected error: %v", err)
	}

	// Check PNG header
	if buf.Len() < 8 {
		t.Fatal("ExportPNG() output too small to be valid PNG")
	}

	pngHeader := buf.Bytes()[:8]
	expectedHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if !bytes.Equal(pngHeader, expectedHeader) {
		t.Errorf("ExportPNG() invalid PNG header: got %v, want %v", pngHeader, expectedHeader)
	}
}

func BenchmarkDecompressRLE(b *testing.B) {
	data := make([]byte, 1000)
	for i := range data {
		if i%10 == 0 {
			data[i] = 0   // Skip marker
			data[i+1] = 5 // Skip 5 pixels
		} else {
			data[i] = byte(i % 256)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decompressRLE(data, 500)
	}
}

func BenchmarkProcessBgra32(b *testing.B) {
	data := make([]byte, 256*256*4) // 256x256 image
	for i := range data {
		data[i] = byte(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		processBgra32(256, 256, data)
	}
}
