// Package spr provides functionality for reading and writing SPR (Sprite) files
// used by Ragnarok Online.
//
// SPR files contain sprite images that can be either paletized (Indexed8) or
// true color (Bgra32). This package supports reading SPR versions 1.0, 2.0, and 2.1.
//
// Example usage:
//
//	data, err := os.ReadFile("sprite.spr")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	sprite, err := spr.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Get image as standard Go image.Image
//	img := sprite.GetImage(0)
//
//	// Export to PNG
//	f, _ := os.Create("output.png")
//	sprite.ExportPNG(0, f)
//	f.Close()
package spr

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
)

// Version represents a SPR format version
type Version float64

const (
	// Version10 is SPR version 1.0
	Version10 Version = 1.0
	// Version20 is SPR version 2.0 (adds Bgra32 support)
	Version20 Version = 2.0
	// Version21 is SPR version 2.1 (adds RLE compression)
	Version21 Version = 2.1
)

// ImageType represents the type of sprite image
type ImageType uint8

const (
	// ImageTypeIndexed8 represents paletized images (8-bit indexed color)
	ImageTypeIndexed8 ImageType = 0
	// ImageTypeBgra32 represents true color images (32-bit BGRA)
	ImageTypeBgra32 ImageType = 1
)

// Sprite represents a SPR sprite file.
//
// A SPR file can contain multiple images, either indexed (paletized) or true color (BGRA32).
// Indexed images use the shared palette at the end of the file.
type Sprite struct {
	// Header contains version and image count information
	Header Header

	// Images contains all sprite frames (indexed and BGRA images)
	Images []Image

	// Palette is the shared color palette for indexed images (1024 bytes = 256 colors × RGBA)
	Palette []byte
}

// Image represents a single sprite frame.
type Image struct {
	// Width of the image in pixels
	Width uint16

	// Height of the image in pixels
	Height uint16

	// Type indicates if this is an indexed (paletized) or true color image
	Type ImageType

	// Pixels contains raw pixel data (indexed palette indices or RGBA)
	Pixels []byte
}

// Decode decodes a SPR file from raw bytes.
//
// The decoding process:
//  1. Reads and validates the header
//  2. Reads all indexed images (if any)
//  3. Reads all BGRA32 images (if any)
//  4. Reads the palette (last 1024 bytes, if indexed images exist)
//
// Returns an error if the file is corrupted or has an invalid format.
//
// Example:
//
//	data, _ := os.ReadFile("sprite.spr")
//	sprite, err := spr.Decode(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Sprite has %d images\n", sprite.ImageCount())
func Decode(data []byte) (*Sprite, error) {
	reader := bytes.NewReader(data)
	sprite := &Sprite{}

	// Read header
	if err := sprite.readHeader(reader); err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Read images
	if err := sprite.readImages(reader); err != nil {
		return nil, fmt.Errorf("failed to read images: %w", err)
	}

	// Read palette if there are indexed images
	if sprite.Header.IndexedCount > 0 {
		if err := sprite.readPalette(reader, int64(len(data))); err != nil {
			return nil, fmt.Errorf("failed to read palette: %w", err)
		}
	}

	return sprite, nil
}

// ImageCount returns the total number of images (frames) in the sprite.
func (s *Sprite) ImageCount() int {
	return len(s.Images)
}

// GetImage returns a specific image frame as a standard Go image.Image.
//
// The image is converted to RGBA format with proper color palette application
// (for indexed images) or color channel reordering (for BGRA32 images).
//
// Returns an error if:
//   - index is out of range
//   - the image type is unsupported
//
// Example:
//
//	img, err := sprite.GetImage(0)
//	if err != nil {
//		log.Fatal(err)
//	}
//	// Use img as standard image.Image
func (s *Sprite) GetImage(index int) (image.Image, error) {
	if index < 0 || index >= len(s.Images) {
		return nil, fmt.Errorf("image index out of range: %d", index)
	}

	img := &s.Images[index]
	bounds := image.Rect(0, 0, int(img.Width), int(img.Height))

	switch img.Type {
	case ImageTypeIndexed8:
		return s.indexed8ToImage(img, bounds), nil
	case ImageTypeBgra32:
		return s.bgra32ToImage(img, bounds), nil
	default:
		return nil, fmt.Errorf("unsupported image type: %d", img.Type)
	}
}

// ExportPNG exports a specific image frame to PNG format.
//
// This is a convenience method that combines GetImage and PNG encoding.
//
// Example:
//
//	f, _ := os.Create("output.png")
//	defer f.Close()
//	err := sprite.ExportPNG(0, f)
func (s *Sprite) ExportPNG(index int, w io.Writer) error {
	img, err := s.GetImage(index)
	if err != nil {
		return err
	}

	return png.Encode(w, img)
}

// EncodePNG encodes an image to PNG format.
// This is a utility function for encoding any image.Image to PNG.
func EncodePNG(img image.Image, w io.Writer) error {
	return png.Encode(w, img)
}

// readHeader reads and validates the SPR header
func (s *Sprite) readHeader(r *bytes.Reader) error {
	if err := binary.Read(r, binary.LittleEndian, &s.Header.Magic); err != nil {
		return fmt.Errorf("failed to read magic: %w", err)
	}

	if !s.Header.IsValid() {
		return fmt.Errorf("invalid SPR file: magic should be 'SP'")
	}

	if err := binary.Read(r, binary.LittleEndian, &s.Header.MinorVersion); err != nil {
		return fmt.Errorf("failed to read minor version: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &s.Header.MajorVersion); err != nil {
		return fmt.Errorf("failed to read major version: %w", err)
	}

	// Read image counts
	if err := binary.Read(r, binary.LittleEndian, &s.Header.IndexedCount); err != nil {
		return fmt.Errorf("failed to read indexed count: %w", err)
	}

	// Bgra32 count only exists in version 2.0+
	if s.Header.GetVersion() >= Version20 {
		if err := binary.Read(r, binary.LittleEndian, &s.Header.BgraCount); err != nil {
			return fmt.Errorf("failed to read bgra count: %w", err)
		}
	}

	return nil
}

// readImages reads all sprite images
func (s *Sprite) readImages(r *bytes.Reader) error {
	totalImages := int(s.Header.IndexedCount) + int(s.Header.BgraCount)
	s.Images = make([]Image, 0, totalImages)

	// Read indexed8 images
	for i := 0; i < int(s.Header.IndexedCount); i++ {
		img, err := s.readIndexed8Image(r)
		if err != nil {
			return fmt.Errorf("failed to read indexed8 image %d: %w", i, err)
		}
		s.Images = append(s.Images, img)
	}

	// Read bgra32 images
	for i := 0; i < int(s.Header.BgraCount); i++ {
		img, err := s.readBgra32Image(r)
		if err != nil {
			return fmt.Errorf("failed to read bgra32 image %d: %w", i, err)
		}
		s.Images = append(s.Images, img)
	}

	return nil
}

// readIndexed8Image reads a paletized image
func (s *Sprite) readIndexed8Image(r *bytes.Reader) (Image, error) {
	var img Image
	img.Type = ImageTypeIndexed8

	if err := binary.Read(r, binary.LittleEndian, &img.Width); err != nil {
		return img, fmt.Errorf("failed to read width: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &img.Height); err != nil {
		return img, fmt.Errorf("failed to read height: %w", err)
	}

	pixelCount := int(img.Width) * int(img.Height)

	// Version 2.1+ uses RLE compression
	if s.Header.GetVersion() >= Version21 {
		var encodedLength uint16
		if err := binary.Read(r, binary.LittleEndian, &encodedLength); err != nil {
			return img, fmt.Errorf("failed to read encoded length: %w", err)
		}

		compressedData := make([]byte, encodedLength)
		if _, err := r.Read(compressedData); err != nil {
			return img, fmt.Errorf("failed to read compressed data: %w", err)
		}

		img.Pixels = decompressRLE(compressedData, pixelCount)
	} else {
		// Version < 2.1: raw data
		img.Pixels = make([]byte, pixelCount)
		if _, err := r.Read(img.Pixels); err != nil {
			return img, fmt.Errorf("failed to read pixel data: %w", err)
		}
	}

	return img, nil
}

// readBgra32Image reads a true color image
func (s *Sprite) readBgra32Image(r *bytes.Reader) (Image, error) {
	var img Image
	img.Type = ImageTypeBgra32

	if err := binary.Read(r, binary.LittleEndian, &img.Width); err != nil {
		return img, fmt.Errorf("failed to read width: %w", err)
	}

	if err := binary.Read(r, binary.LittleEndian, &img.Height); err != nil {
		return img, fmt.Errorf("failed to read height: %w", err)
	}

	// Bgra32: 4 bytes per pixel (ABGR format, bottom-to-top)
	dataSize := int(img.Width) * int(img.Height) * 4
	rawData := make([]byte, dataSize)

	if _, err := r.Read(rawData); err != nil {
		return img, fmt.Errorf("failed to read pixel data: %w", err)
	}

	// Process: flip vertical + reorder ABGR → RGBA
	img.Pixels = processBgra32(int(img.Width), int(img.Height), rawData)

	return img, nil
}

// readPalette reads the sprite palette from the end of file
func (s *Sprite) readPalette(r *bytes.Reader, fileLength int64) error {
	// Palette is always at the last 1024 bytes
	paletteOffset := fileLength - 1024
	if _, err := r.Seek(paletteOffset, io.SeekStart); err != nil {
		return fmt.Errorf("failed to seek to palette: %w", err)
	}

	s.Palette = make([]byte, 1024)
	if _, err := r.Read(s.Palette); err != nil {
		return fmt.Errorf("failed to read palette: %w", err)
	}

	// Fix alpha values: all opaque except index 0 (transparent)
	for i := 0; i < 256; i++ {
		s.Palette[4*i+3] = 255
	}
	s.Palette[3] = 0 // Index 0 is transparent

	return nil
}

// indexed8ToImage converts indexed8 pixels to image.Image
func (s *Sprite) indexed8ToImage(img *Image, bounds image.Rectangle) image.Image {
	rgba := image.NewRGBA(bounds)

	for y := 0; y < int(img.Height); y++ {
		for x := 0; x < int(img.Width); x++ {
			paletteIndex := img.Pixels[y*int(img.Width)+x]
			offset := int(paletteIndex) * 4

			r := s.Palette[offset+0]
			g := s.Palette[offset+1]
			b := s.Palette[offset+2]
			a := s.Palette[offset+3]

			rgba.Set(x, y, color.RGBA{R: r, G: g, B: b, A: a})
		}
	}

	return rgba
}

// bgra32ToImage converts bgra32 pixels to image.Image
func (s *Sprite) bgra32ToImage(img *Image, bounds image.Rectangle) image.Image {
	rgba := image.NewRGBA(bounds)

	// Pixels already processed (flipped and reordered)
	for y := 0; y < int(img.Height); y++ {
		for x := 0; x < int(img.Width); x++ {
			offset := 4 * (y*int(img.Width) + x)

			r := img.Pixels[offset+0]
			g := img.Pixels[offset+1]
			b := img.Pixels[offset+2]
			a := img.Pixels[offset+3]

			rgba.Set(x, y, color.RGBA{R: r, G: g, B: b, A: a})
		}
	}

	return rgba
}

// decompressRLE decompresses RLE-encoded indexed8 data
// RLE format: 0x00 N means "skip N pixels", otherwise copy byte literally
func decompressRLE(data []byte, decompressedLength int) []byte {
	decompressed := make([]byte, decompressedLength)
	position := 0

	for k := 0; k < len(data); k++ {
		byteRead := data[k]

		if byteRead == 0 {
			// Skip N pixels (transparent)
			k++
			if k < len(data) {
				position += int(data[k])
			}
		} else {
			// Copy literal byte
			if position < decompressedLength {
				decompressed[position] = byteRead
				position++
			}
		}
	}

	return decompressed
}

// processBgra32 flips vertically and reorders ABGR → RGBA
func processBgra32(width, height int, rawData []byte) []byte {
	output := make([]byte, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Source: bottom-to-top, ABGR format
			srcIndex := 4 * ((height-y-1)*width + x)

			// Destination: top-to-bottom, RGBA format
			dstIndex := 4 * (width*y + x)

			// Reorder: ABGR → RGBA
			output[dstIndex+0] = rawData[srcIndex+3] // R
			output[dstIndex+1] = rawData[srcIndex+2] // G
			output[dstIndex+2] = rawData[srcIndex+1] // B
			output[dstIndex+3] = rawData[srcIndex+0] // A
		}
	}

	return output
}
