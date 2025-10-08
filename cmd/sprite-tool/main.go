// Sprite Tool - Command-line tool for working with SPR/ACT files
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "info":
		handleInfo()
	case "convert":
		handleConvert()
	case "extract":
		handleExtract()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Sprite Tool - Command-line tool for SPR/ACT files")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  sprite-tool info <sprite.spr>")
	fmt.Println("      Display information about a sprite file")
	fmt.Println()
	fmt.Println("  sprite-tool convert <sprite.spr> [output.png]")
	fmt.Println("      Convert first frame to PNG (default: sprite.png)")
	fmt.Println()
	fmt.Println("  sprite-tool extract <sprite.spr> <index> [output.png]")
	fmt.Println("      Extract specific frame to PNG (default: sprite_<index>.png)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  sprite-tool info npc.spr")
	fmt.Println("  sprite-tool convert npc.spr npc.png")
	fmt.Println("  sprite-tool extract npc.spr 0 npc_frame0.png")
}

func handleInfo() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: sprite-tool info <sprite.spr>\n")
		os.Exit(1)
	}

	spriteFile := os.Args[2]

	// Read sprite file
	data, err := os.ReadFile(spriteFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Decode sprite
	sprite, err := spr.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding sprite: %v\n", err)
		os.Exit(1)
	}

	// Display information
	fmt.Printf("Sprite File: %s\n", spriteFile)
	fmt.Printf("Version: %.1f\n", sprite.Header.GetVersion())
	fmt.Printf("Total Images: %d\n", sprite.ImageCount())
	fmt.Printf("  Indexed8: %d\n", sprite.Header.IndexedCount)
	fmt.Printf("  Bgra32: %d\n", sprite.Header.BgraCount)
	fmt.Println()

	// Display image details
	fmt.Println("Images:")
	for i, img := range sprite.Images {
		imgType := "Indexed8"
		if img.Type == spr.ImageTypeBgra32 {
			imgType = "Bgra32"
		}
		fmt.Printf("  [%d] %dx%d (%s)\n", i, img.Width, img.Height, imgType)
	}
}

func handleConvert() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: sprite-tool convert <sprite.spr> [output.png]\n")
		os.Exit(1)
	}

	spriteFile := os.Args[2]

	// Determine output filename
	outputFile := "sprite.png"
	if len(os.Args) >= 4 {
		outputFile = os.Args[3]
	} else {
		// Use sprite filename with .png extension
		base := filepath.Base(spriteFile)
		ext := filepath.Ext(base)
		outputFile = base[:len(base)-len(ext)] + ".png"
	}

	// Read sprite file
	data, err := os.ReadFile(spriteFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Decode sprite
	sprite, err := spr.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding sprite: %v\n", err)
		os.Exit(1)
	}

	if sprite.ImageCount() == 0 {
		fmt.Fprintf(os.Stderr, "Error: sprite has no images\n")
		os.Exit(1)
	}

	// Create output file
	out, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer out.Close()

	// Export first image to PNG
	if err := sprite.ExportPNG(0, out); err != nil {
		fmt.Fprintf(os.Stderr, "Error exporting PNG: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Converted %s -> %s\n", spriteFile, outputFile)
	fmt.Printf("Image: %dx%d\n", sprite.Images[0].Width, sprite.Images[0].Height)
}

func handleExtract() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: sprite-tool extract <sprite.spr> <index> [output.png]\n")
		os.Exit(1)
	}

	spriteFile := os.Args[2]
	indexStr := os.Args[3]

	// Parse index
	index, err := strconv.Atoi(indexStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid index: %s\n", indexStr)
		os.Exit(1)
	}

	// Determine output filename
	outputFile := fmt.Sprintf("sprite_%d.png", index)
	if len(os.Args) >= 5 {
		outputFile = os.Args[4]
	}

	// Read sprite file
	data, err := os.ReadFile(spriteFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Decode sprite
	sprite, err := spr.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding sprite: %v\n", err)
		os.Exit(1)
	}

	// Validate index
	if index < 0 || index >= sprite.ImageCount() {
		fmt.Fprintf(os.Stderr, "Error: index %d out of range (0-%d)\n", index, sprite.ImageCount()-1)
		os.Exit(1)
	}

	// Create output file
	out, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer out.Close()

	// Export image to PNG
	if err := sprite.ExportPNG(index, out); err != nil {
		fmt.Fprintf(os.Stderr, "Error exporting PNG: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Extracted frame %d from %s -> %s\n", index, spriteFile, outputFile)
	fmt.Printf("Image: %dx%d\n", sprite.Images[index].Width, sprite.Images[index].Height)
}
