// Package pal provides functionality for reading and writing PAL (Palette) files
// used by Ragnarok Online.
//
// PAL files are external palette files that can be used with indexed (paletized)
// SPR sprites instead of the embedded palette. This allows sprite recoloring
// without modifying the sprite file itself.
//
// A PAL file contains exactly 256 colors (1024 bytes = 256 × 4 bytes RGBA).
//
// Example usage:
//
//	// Load palette from file
//	data, err := os.ReadFile("palette.pal")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	palette, err := pal.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Use with sprite
//	color := palette.GetColor(127) // Get color at index 127
//
//	// Create new palette
//	newPal := pal.NewPalette()
//	newPal.SetColor(0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
//
//	// Save to file
//	data = newPal.Encode()
//	os.WriteFile("output.pal", data, 0644)
package pal

import (
	"fmt"
	"image/color"
)

const (
	// PaletteSize is the number of colors in a palette (256)
	PaletteSize = 256

	// PaletteDataSize is the size of palette data in bytes (1024 = 256 colors × 4 bytes)
	PaletteDataSize = 1024
)

// Palette represents a PAL palette file.
//
// A palette contains exactly 256 RGBA colors (1024 bytes total).
// Index 0 is typically used for transparency.
type Palette struct {
	// Data contains raw palette data (1024 bytes = 256 colors × RGBA)
	Data []byte
}

// Decode decodes a PAL file from raw bytes.
//
// The palette file must be exactly 1024 bytes (256 colors × 4 bytes RGBA).
//
// Returns an error if the data size is invalid.
//
// Example:
//
//	data, _ := os.ReadFile("palette.pal")
//	palette, err := pal.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
func Decode(data []byte) (*Palette, error) {
	if len(data) != PaletteDataSize {
		return nil, fmt.Errorf("invalid palette size: expected %d bytes, got %d", PaletteDataSize, len(data))
	}

	p := &Palette{
		Data: make([]byte, PaletteDataSize),
	}
	copy(p.Data, data)

	// Fix alpha values: all opaque except index 0 (transparent)
	for i := 0; i < PaletteSize; i++ {
		p.Data[4*i+3] = 255
	}
	p.Data[3] = 0 // Index 0 is transparent

	return p, nil
}

// NewPalette creates a new empty palette.
//
// All colors are initialized to black (0, 0, 0, 255) except index 0
// which is transparent (0, 0, 0, 0).
//
// Example:
//
//	palette := pal.NewPalette()
//	palette.SetColor(1, color.RGBA{R: 255, G: 0, B: 0, A: 255})
func NewPalette() *Palette {
	p := &Palette{
		Data: make([]byte, PaletteDataSize),
	}

	// Initialize all colors to opaque black
	for i := 0; i < PaletteSize; i++ {
		p.Data[4*i+3] = 255
	}
	// Index 0 is transparent
	p.Data[3] = 0

	return p
}

// Encode encodes the palette to raw bytes.
//
// Returns exactly 1024 bytes of palette data.
//
// Example:
//
//	data := palette.Encode()
//	os.WriteFile("output.pal", data, 0644)
func (p *Palette) Encode() []byte {
	output := make([]byte, PaletteDataSize)
	copy(output, p.Data)
	return output
}

// GetColor returns the color at the specified palette index.
//
// Returns an error if index is out of range (0-255).
//
// Example:
//
//	c, err := palette.GetColor(127)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Color: R=%d G=%d B=%d A=%d\n", c.R, c.G, c.B, c.A)
func (p *Palette) GetColor(index int) (color.RGBA, error) {
	if index < 0 || index >= PaletteSize {
		return color.RGBA{}, fmt.Errorf("palette index out of range: %d (valid: 0-%d)", index, PaletteSize-1)
	}

	offset := index * 4
	return color.RGBA{
		R: p.Data[offset+0],
		G: p.Data[offset+1],
		B: p.Data[offset+2],
		A: p.Data[offset+3],
	}, nil
}

// SetColor sets the color at the specified palette index.
//
// Returns an error if index is out of range (0-255).
//
// Example:
//
//	err := palette.SetColor(127, color.RGBA{R: 255, G: 0, B: 0, A: 255})
//	if err != nil {
//		log.Fatal(err)
//	}
func (p *Palette) SetColor(index int, c color.RGBA) error {
	if index < 0 || index >= PaletteSize {
		return fmt.Errorf("palette index out of range: %d (valid: 0-%d)", index, PaletteSize-1)
	}

	offset := index * 4
	p.Data[offset+0] = c.R
	p.Data[offset+1] = c.G
	p.Data[offset+2] = c.B
	p.Data[offset+3] = c.A

	return nil
}

// GetColorPalette returns the palette as a standard Go color.Palette.
//
// This can be used with image drawing functions.
//
// Example:
//
//	goPalette := palette.GetColorPalette()
//	img := image.NewPaletted(bounds, goPalette)
func (p *Palette) GetColorPalette() color.Palette {
	palette := make(color.Palette, PaletteSize)

	for i := 0; i < PaletteSize; i++ {
		offset := i * 4
		palette[i] = color.RGBA{
			R: p.Data[offset+0],
			G: p.Data[offset+1],
			B: p.Data[offset+2],
			A: p.Data[offset+3],
		}
	}

	return palette
}

// FromColorPalette creates a palette from a standard Go color.Palette.
//
// If the palette has more than 256 colors, only the first 256 are used.
// If it has fewer than 256 colors, the remaining colors are filled with black.
//
// Example:
//
//	goPalette := color.Palette{...}
//	palette := pal.FromColorPalette(goPalette)
func FromColorPalette(cp color.Palette) *Palette {
	p := NewPalette()

	for i := 0; i < PaletteSize && i < len(cp); i++ {
		r, g, b, a := cp[i].RGBA()
		// Convert from uint32 (0-65535) to uint8 (0-255)
		p.Data[4*i+0] = uint8(r >> 8)
		p.Data[4*i+1] = uint8(g >> 8)
		p.Data[4*i+2] = uint8(b >> 8)
		p.Data[4*i+3] = uint8(a >> 8)
	}

	return p
}

// Clone creates a deep copy of the palette.
//
// Example:
//
//	newPal := palette.Clone()
//	newPal.SetColor(0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
//	// Original palette is unchanged
func (p *Palette) Clone() *Palette {
	clone := &Palette{
		Data: make([]byte, PaletteDataSize),
	}
	copy(clone.Data, p.Data)
	return clone
}
