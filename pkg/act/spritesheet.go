package act

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"

	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

// SpriteSheetLayout defines how frames are arranged in a sprite sheet
type SpriteSheetLayout int

const (
	// LayoutHorizontal arranges frames in a single row
	LayoutHorizontal SpriteSheetLayout = iota
	// LayoutVertical arranges frames in a single column
	LayoutVertical
	// LayoutGrid arranges frames in a grid (auto-sized to be roughly square)
	LayoutGrid
)

// GenerateSpriteSheet creates a sprite sheet image containing all frames of an action
//
// Parameters:
//   - sprite: The SPR sprite file containing image frames
//   - actionIndex: Which action/animation to render (0-based)
//   - layout: How to arrange frames (horizontal, vertical, or grid)
//   - padding: Pixels of spacing between frames
//
// Returns an image containing all frames arranged according to layout.
//
// Example:
//
//	sheet, err := anim.GenerateSpriteSheet(sprite, 0, act.LayoutGrid, 2)
//	if err != nil {
//		log.Fatal(err)
//	}
//	// Save sprite sheet
//	f, _ := os.Create("spritesheet.png")
//	png.Encode(f, sheet)
func (a *Animation) GenerateSpriteSheet(sprite *spr.Sprite, actionIndex int, layout SpriteSheetLayout, padding int) (image.Image, error) {
	// Validate action index
	if actionIndex < 0 || actionIndex >= len(a.Actions) {
		return nil, fmt.Errorf("action index out of range: %d (max: %d)", actionIndex, len(a.Actions)-1)
	}

	action := &a.Actions[actionIndex]
	frameCount := len(action.Frames)

	if frameCount == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
	}

	// Render all frames
	frames := make([]image.Image, frameCount)
	maxWidth, maxHeight := 0, 0

	for i := 0; i < frameCount; i++ {
		frame, err := a.Render(sprite, actionIndex, i)
		if err != nil {
			return nil, fmt.Errorf("failed to render frame %d: %w", i, err)
		}
		frames[i] = frame

		bounds := frame.Bounds()
		if bounds.Dx() > maxWidth {
			maxWidth = bounds.Dx()
		}
		if bounds.Dy() > maxHeight {
			maxHeight = bounds.Dy()
		}
	}

	// Calculate grid dimensions
	var cols, rows int
	switch layout {
	case LayoutHorizontal:
		cols = frameCount
		rows = 1
	case LayoutVertical:
		cols = 1
		rows = frameCount
	case LayoutGrid:
		// Try to make a square-ish grid
		cols = int(sqrt(frameCount))
		rows = (frameCount + cols - 1) / cols
	}

	// Calculate sheet size
	sheetWidth := cols*maxWidth + (cols-1)*padding
	sheetHeight := rows*maxHeight + (rows-1)*padding

	// Create output image
	sheet := image.NewRGBA(image.Rect(0, 0, sheetWidth, sheetHeight))

	// Draw frames onto sheet
	for i, frame := range frames {
		row := i / cols
		col := i % cols

		x := col * (maxWidth + padding)
		y := row * (maxHeight + padding)

		// Center frame in its cell
		frameBounds := frame.Bounds()
		offsetX := (maxWidth - frameBounds.Dx()) / 2
		offsetY := (maxHeight - frameBounds.Dy()) / 2

		dstRect := image.Rect(
			x+offsetX,
			y+offsetY,
			x+offsetX+frameBounds.Dx(),
			y+offsetY+frameBounds.Dy(),
		)

		draw.Draw(sheet, dstRect, frame, frameBounds.Min, draw.Over)
	}

	return sheet, nil
}

// ExportSpriteSheet generates and saves a sprite sheet to a writer
//
// This is a convenience method that combines GenerateSpriteSheet and PNG encoding.
//
// Example:
//
//	f, _ := os.Create("spritesheet.png")
//	defer f.Close()
//	err := anim.ExportSpriteSheet(f, sprite, 0, act.LayoutGrid, 2)
func (a *Animation) ExportSpriteSheet(w io.Writer, sprite *spr.Sprite, actionIndex int, layout SpriteSheetLayout, padding int) error {
	sheet, err := a.GenerateSpriteSheet(sprite, actionIndex, layout, padding)
	if err != nil {
		return err
	}

	return png.Encode(w, sheet)
}

// sqrt calculates integer square root (ceiling)
func sqrt(n int) int {
	if n <= 1 {
		return n
	}

	// Newton's method for integer square root
	x := n
	y := (x + 1) / 2

	for y < x {
		x = y
		y = (x + n/x) / 2
	}

	return x
}
