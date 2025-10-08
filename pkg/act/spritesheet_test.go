package act

import (
	"bytes"
	"image/png"
	"testing"
)

func TestGenerateSpriteSheet_InvalidActionIndex(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{Frames: []Frame{{}}},
		},
	}
	sprite := createTestSprite()

	_, err := anim.GenerateSpriteSheet(sprite, -1, LayoutGrid, 2)
	if err == nil {
		t.Error("Expected error for negative action index")
	}

	_, err = anim.GenerateSpriteSheet(sprite, 99, LayoutGrid, 2)
	if err == nil {
		t.Error("Expected error for out of range action index")
	}
}

func TestGenerateSpriteSheet_EmptyAction(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{Frames: []Frame{}}, // No frames
		},
	}
	sprite := createTestSprite()

	sheet, err := anim.GenerateSpriteSheet(sprite, 0, LayoutGrid, 2)
	if err != nil {
		t.Errorf("GenerateSpriteSheet() unexpected error: %v", err)
	}

	if sheet == nil {
		t.Error("Expected non-nil image for empty action")
	}
}

func TestGenerateSpriteSheet_HorizontalLayout(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
				},
			},
		},
	}
	sprite := createTestSprite()

	sheet, err := anim.GenerateSpriteSheet(sprite, 0, LayoutHorizontal, 2)
	if err != nil {
		t.Errorf("GenerateSpriteSheet() unexpected error: %v", err)
	}

	if sheet == nil {
		t.Fatal("Expected non-nil image")
	}

	bounds := sheet.Bounds()
	// 3 frames horizontally with 2px padding = should be wider than tall
	if bounds.Dx() <= bounds.Dy() {
		t.Errorf("Horizontal layout should be wider than tall, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateSpriteSheet_VerticalLayout(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
				},
			},
		},
	}
	sprite := createTestSprite()

	sheet, err := anim.GenerateSpriteSheet(sprite, 0, LayoutVertical, 2)
	if err != nil {
		t.Errorf("GenerateSpriteSheet() unexpected error: %v", err)
	}

	if sheet == nil {
		t.Fatal("Expected non-nil image")
	}

	bounds := sheet.Bounds()
	// 3 frames vertically = should be taller than wide
	if bounds.Dy() <= bounds.Dx() {
		t.Errorf("Vertical layout should be taller than wide, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateSpriteSheet_GridLayout(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
				},
			},
		},
	}
	sprite := createTestSprite()

	sheet, err := anim.GenerateSpriteSheet(sprite, 0, LayoutGrid, 2)
	if err != nil {
		t.Errorf("GenerateSpriteSheet() unexpected error: %v", err)
	}

	if sheet == nil {
		t.Fatal("Expected non-nil image")
	}

	bounds := sheet.Bounds()
	// Grid layout should try to be roughly square
	aspectRatio := float64(bounds.Dx()) / float64(bounds.Dy())
	if aspectRatio < 0.5 || aspectRatio > 2.0 {
		t.Errorf("Grid layout should be roughly square, got aspect ratio %.2f (%dx%d)",
			aspectRatio, bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateSpriteSheet_WithPadding(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
				},
			},
		},
	}
	sprite := createTestSprite()

	// With no padding
	sheet0, _ := anim.GenerateSpriteSheet(sprite, 0, LayoutHorizontal, 0)
	bounds0 := sheet0.Bounds()

	// With padding
	sheet5, _ := anim.GenerateSpriteSheet(sprite, 0, LayoutHorizontal, 5)
	bounds5 := sheet5.Bounds()

	// Sheet with padding should be larger
	if bounds5.Dx() <= bounds0.Dx() {
		t.Error("Sheet with padding should be wider")
	}
}

func TestExportSpriteSheet(t *testing.T) {
	anim := &Animation{
		Actions: []Action{
			{
				Frames: []Frame{
					{Layers: []Layer{{SpriteIndex: 0, Width: 4, Height: 4}}},
				},
			},
		},
	}
	sprite := createTestSprite()

	var buf bytes.Buffer
	err := anim.ExportSpriteSheet(&buf, sprite, 0, LayoutGrid, 2)
	if err != nil {
		t.Errorf("ExportSpriteSheet() failed: %v", err)
	}

	// Verify it's valid PNG
	_, err = png.Decode(&buf)
	if err != nil {
		t.Errorf("Exported sprite sheet is not valid PNG: %v", err)
	}
}

func TestSqrt(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 1},
		{4, 2},
		{9, 3},
		{10, 3}, // ceiling
		{16, 4},
		{17, 4}, // ceiling
		{100, 10},
	}

	for _, tt := range tests {
		result := sqrt(tt.input)
		if result != tt.expected {
			t.Errorf("sqrt(%d) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}
