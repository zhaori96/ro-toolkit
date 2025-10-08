// Example: Test ACT parsing
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/act"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <sprite.act>")
		os.Exit(1)
	}

	actFile := os.Args[1]

	// Read ACT file
	fmt.Printf("Loading animation: %s\n", actFile)
	data, err := os.ReadFile(actFile)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	// Decode animation
	anim, err := act.Decode(data)
	if err != nil {
		log.Fatalf("Failed to decode animation: %v", err)
	}

	// Print animation information
	fmt.Printf("\nAnimation Information:\n")
	fmt.Printf("  Version: %.1f\n", anim.Header.GetVersion())
	fmt.Printf("  Total Actions: %d\n", anim.ActionCount())
	fmt.Printf("  Sound Files: %d\n", len(anim.SoundFiles))
	fmt.Println()

	// Display action details (first 5 or all if less than 5)
	maxActions := 5
	if anim.ActionCount() < maxActions {
		maxActions = anim.ActionCount()
	}

	fmt.Printf("First %d Actions:\n", maxActions)
	for i := 0; i < maxActions; i++ {
		action := anim.Actions[i]
		fmt.Printf("  Action %d:\n", i)
		fmt.Printf("    Frames: %d\n", len(action.Frames))
		fmt.Printf("    Animation Speed: %.1f\n", action.AnimationSpeed)

		// Show first frame details
		if len(action.Frames) > 0 {
			frame := action.Frames[0]
			fmt.Printf("    First Frame:\n")
			fmt.Printf("      Layers: %d\n", len(frame.Layers))
			fmt.Printf("      Anchors: %d\n", len(frame.Anchors))
			fmt.Printf("      Sound ID: %d\n", frame.SoundID)

			// Show first layer details
			if len(frame.Layers) > 0 {
				layer := frame.Layers[0]
				fmt.Printf("      First Layer:\n")
				fmt.Printf("        Offset: (%d, %d)\n", layer.OffsetX, layer.OffsetY)
				fmt.Printf("        Sprite Index: %d\n", layer.SpriteIndex)
				fmt.Printf("        Scale: (%.2f, %.2f)\n", layer.ScaleX, layer.ScaleY)
				fmt.Printf("        Rotation: %d\n", layer.Rotation)
				fmt.Printf("        Mirror: %v\n", layer.Mirror)
				fmt.Printf("        Color: RGBA(%d,%d,%d,%d)\n",
					layer.Color.R, layer.Color.G, layer.Color.B, layer.Color.A)
			}
		}
		fmt.Println()
	}

	fmt.Println("Done!")
}
