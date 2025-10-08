// Example: Convert SPR sprite to PNG
//
// This example demonstrates how to:
// 1. Load a SPR file from disk
// 2. Decode the sprite
// 3. Export individual frames to PNG
//
// Usage:
//
//	go run main.go <sprite.spr>
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <sprite.spr>")
		os.Exit(1)
	}

	spriteFile := os.Args[1]

	// Read sprite file
	fmt.Printf("Loading sprite: %s\n", spriteFile)
	data, err := os.ReadFile(spriteFile)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	// Decode sprite
	sprite, err := spr.Decode(data)
	if err != nil {
		log.Fatalf("Failed to decode sprite: %v", err)
	}

	// Print sprite information
	fmt.Printf("\nSprite Information:\n")
	fmt.Printf("  Version: %.1f\n", sprite.Header.GetVersion())
	fmt.Printf("  Total Images: %d\n", sprite.ImageCount())
	fmt.Printf("  Indexed8 Images: %d\n", sprite.Header.IndexedCount)
	fmt.Printf("  Bgra32 Images: %d\n", sprite.Header.BgraCount)
	fmt.Println()

	// Export first 5 frames (or all if less than 5)
	maxFrames := 5
	if sprite.ImageCount() < maxFrames {
		maxFrames = sprite.ImageCount()
	}

	if maxFrames == 0 {
		fmt.Println("Warning: Sprite has no images to export")
		return
	}

	// Get base filename without extension
	base := filepath.Base(spriteFile)
	ext := filepath.Ext(base)
	baseName := base[:len(base)-len(ext)]

	fmt.Printf("Exporting first %d frame(s):\n", maxFrames)

	for i := 0; i < maxFrames; i++ {
		outputFile := fmt.Sprintf("%s_frame_%d.png", baseName, i)

		// Create output file
		out, err := os.Create(outputFile)
		if err != nil {
			log.Printf("Failed to create output file %s: %v", outputFile, err)
			continue
		}

		// Export to PNG
		if err := sprite.ExportPNG(i, out); err != nil {
			log.Printf("Failed to export frame %d: %v", i, err)
			out.Close()
			continue
		}

		out.Close()

		// Print image details
		img := sprite.Images[i]
		imgType := "Indexed8"
		if img.Type == spr.ImageTypeBgra32 {
			imgType = "Bgra32"
		}

		fmt.Printf("  ✓ Frame %d: %dx%d (%s) -> %s\n",
			i, img.Width, img.Height, imgType, outputFile)
	}

	fmt.Println("\nDone!")
}
