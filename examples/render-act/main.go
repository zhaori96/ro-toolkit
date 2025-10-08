// Example: Render ACT animation frames
//
// This example demonstrates how to:
// 1. Load SPR and ACT files
// 2. Render animation frames
// 3. Export frames as PNG images
//
// Usage:
//
//	go run main.go <sprite.spr> <sprite.act> [action] [output-dir]
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/zhaori96/ro-toolkit/pkg/act"
	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <sprite.spr> <sprite.act> [action] [output-dir]")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go run main.go sprite.spr sprite.act")
		fmt.Println("  go run main.go sprite.spr sprite.act 0")
		fmt.Println("  go run main.go sprite.spr sprite.act 0 ./output")
		os.Exit(1)
	}

	sprFile := os.Args[1]
	actFile := os.Args[2]

	// Parse action index (default: 0)
	actionIndex := 0
	if len(os.Args) >= 4 {
		fmt.Sscanf(os.Args[3], "%d", &actionIndex)
	}

	// Parse output directory (default: current directory)
	outputDir := "."
	if len(os.Args) >= 5 {
		outputDir = os.Args[4]
	}

	// Create output directory if needed
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Load SPR file
	fmt.Printf("Loading sprite: %s\n", sprFile)
	sprData, err := os.ReadFile(sprFile)
	if err != nil {
		log.Fatalf("Failed to read SPR file: %v", err)
	}

	sprite, err := spr.Decode(sprData)
	if err != nil {
		log.Fatalf("Failed to decode SPR: %v", err)
	}

	fmt.Printf("  Version: %.1f\n", sprite.Header.GetVersion())
	fmt.Printf("  Images: %d\n", sprite.ImageCount())

	// Load ACT file
	fmt.Printf("\nLoading animation: %s\n", actFile)
	actData, err := os.ReadFile(actFile)
	if err != nil {
		log.Fatalf("Failed to read ACT file: %v", err)
	}

	anim, err := act.Decode(actData)
	if err != nil {
		log.Fatalf("Failed to decode ACT: %v", err)
	}

	fmt.Printf("  Version: %.1f\n", anim.Header.GetVersion())
	fmt.Printf("  Actions: %d\n", anim.ActionCount())

	// Validate action index
	if actionIndex < 0 || actionIndex >= anim.ActionCount() {
		log.Fatalf("Action index %d out of range (0-%d)", actionIndex, anim.ActionCount()-1)
	}

	action := anim.Actions[actionIndex]
	fmt.Printf("\nRendering action %d (%d frames):\n", actionIndex, len(action.Frames))

	// Get base filename
	baseName := filepath.Base(sprFile)
	ext := filepath.Ext(baseName)
	baseName = baseName[:len(baseName)-len(ext)]

	// Render all frames
	for i := 0; i < len(action.Frames); i++ {
		outputFile := filepath.Join(outputDir, fmt.Sprintf("%s_action_%d_frame_%d.png", baseName, actionIndex, i))

		// Render frame
		img, err := anim.Render(sprite, actionIndex, i)
		if err != nil {
			log.Printf("  ✗ Frame %d: %v", i, err)
			continue
		}

		// Save as PNG
		out, err := os.Create(outputFile)
		if err != nil {
			log.Printf("  ✗ Frame %d: failed to create output: %v", i, err)
			continue
		}

		// Use PNG encoder
		if err := spr.EncodePNG(img, out); err != nil {
			log.Printf("  ✗ Frame %d: failed to encode PNG: %v", i, err)
			out.Close()
			continue
		}

		out.Close()

		bounds := img.Bounds()
		fmt.Printf("  ✓ Frame %d: %dx%d -> %s\n", i, bounds.Dx(), bounds.Dy(), outputFile)
	}

	fmt.Println("\nDone!")
}
