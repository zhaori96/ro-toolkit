package act

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/zhaori96/ro-toolkit/pkg/spr"
)

// Render renders a specific animation frame by compositing all layers.
//
// This method takes a sprite (SPR file) and renders a frame from a specific action,
// applying all layer transformations (position, scale, mirror, color tint).
//
// Parameters:
//   - sprite: The SPR sprite file containing image frames
//   - actionIndex: Which action/animation to render (0-based)
//   - frameIndex: Which frame within that action (0-based)
//
// Returns the composed image with all layers rendered, or an error if indices are invalid.
//
// Example:
//
//	// Load SPR and ACT files
//	sprData, _ := os.ReadFile("sprite.spr")
//	actData, _ := os.ReadFile("sprite.act")
//	sprite, _ := spr.Decode(sprData)
//	anim, _ := act.Decode(actData)
//
//	// Render first frame of idle action
//	img, err := anim.Render(sprite, 0, 0)
func (a *Animation) Render(sprite *spr.Sprite, actionIndex, frameIndex int) (image.Image, error) {
	// Validate action index
	if actionIndex < 0 || actionIndex >= len(a.Actions) {
		return nil, fmt.Errorf("action index out of range: %d (max: %d)", actionIndex, len(a.Actions)-1)
	}

	action := &a.Actions[actionIndex]

	// Validate frame index
	if frameIndex < 0 || frameIndex >= len(action.Frames) {
		return nil, fmt.Errorf("frame index out of range: %d (max: %d)", frameIndex, len(action.Frames)-1)
	}

	frame := &action.Frames[frameIndex]

	// If no layers, return empty image
	if len(frame.Layers) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
	}

	// Calculate bounding box for all layers
	bounds := calculateFrameBounds(sprite, frame)

	// Create output image
	output := image.NewRGBA(bounds)

	// Render each layer in order
	for _, layer := range frame.Layers {
		if err := renderLayer(output, sprite, &layer, bounds); err != nil {
			// Skip invalid layers but continue rendering
			continue
		}
	}

	return output, nil
}

// calculateFrameBounds calculates the bounding box needed to fit all layers
func calculateFrameBounds(sprite *spr.Sprite, frame *Frame) image.Rectangle {
	if len(frame.Layers) == 0 {
		return image.Rect(0, 0, 128, 128) // Default size
	}

	minX, minY := math.MaxInt32, math.MaxInt32
	maxX, maxY := math.MinInt32, math.MinInt32

	for _, layer := range frame.Layers {
		// Get sprite image bounds
		spriteIndex := int(layer.SpriteIndex)
		if spriteIndex < 0 || spriteIndex >= sprite.ImageCount() {
			continue
		}

		sprImg := sprite.Images[spriteIndex]
		width := int(sprImg.Width)
		height := int(sprImg.Height)

		// Apply scale
		scaledWidth := int(float64(width) * math.Abs(float64(layer.ScaleX)))
		scaledHeight := int(float64(height) * math.Abs(float64(layer.ScaleY)))

		// Calculate position
		x := int(layer.OffsetX)
		y := int(layer.OffsetY)

		// Update bounds
		if x < minX {
			minX = x
		}
		if y < minY {
			minY = y
		}
		if x+scaledWidth > maxX {
			maxX = x + scaledWidth
		}
		if y+scaledHeight > maxY {
			maxY = y + scaledHeight
		}
	}

	// Add padding
	padding := 10
	minX -= padding
	minY -= padding
	maxX += padding
	maxY += padding

	// Ensure positive dimensions
	if maxX <= minX {
		maxX = minX + 128
	}
	if maxY <= minY {
		maxY = minY + 128
	}

	return image.Rect(minX, minY, maxX, maxY)
}

// renderLayer renders a single layer onto the output image
func renderLayer(dst *image.RGBA, sprite *spr.Sprite, layer *Layer, bounds image.Rectangle) error {
	// Get sprite image
	spriteIndex := int(layer.SpriteIndex)
	if spriteIndex < 0 || spriteIndex >= sprite.ImageCount() {
		return fmt.Errorf("sprite index out of range: %d", spriteIndex)
	}

	sprImg, err := sprite.GetImage(spriteIndex)
	if err != nil {
		return err
	}

	// Convert to RGBA if needed
	var srcRGBA *image.RGBA
	if rgba, ok := sprImg.(*image.RGBA); ok {
		srcRGBA = rgba
	} else {
		srcBounds := sprImg.Bounds()
		srcRGBA = image.NewRGBA(srcBounds)
		draw.Draw(srcRGBA, srcBounds, sprImg, srcBounds.Min, draw.Src)
	}

	// Apply transformations
	transformed := applyTransformations(srcRGBA, layer)

	// Calculate destination position (relative to bounds)
	dstX := int(layer.OffsetX) - bounds.Min.X
	dstY := int(layer.OffsetY) - bounds.Min.Y

	// Draw transformed image
	dstRect := image.Rect(dstX, dstY, dstX+transformed.Bounds().Dx(), dstY+transformed.Bounds().Dy())
	draw.Draw(dst, dstRect, transformed, transformed.Bounds().Min, draw.Over)

	return nil
}

// applyTransformations applies scale, mirror, rotation, and color to a sprite
func applyTransformations(src *image.RGBA, layer *Layer) *image.RGBA {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Calculate new dimensions with scale
	scaledWidth := int(float64(width) * math.Abs(float64(layer.ScaleX)))
	scaledHeight := int(float64(height) * math.Abs(float64(layer.ScaleY)))

	if scaledWidth == 0 {
		scaledWidth = 1
	}
	if scaledHeight == 0 {
		scaledHeight = 1
	}

	// Optimization: if no transformation needed, return source
	if scaledWidth == width && scaledHeight == height &&
		!layer.Mirror &&
		layer.Color.R == 255 && layer.Color.G == 255 &&
		layer.Color.B == 255 && layer.Color.A == 255 &&
		layer.Rotation == 0 {
		return src
	}

	// First apply scale and mirror
	scaled := image.NewRGBA(image.Rect(0, 0, scaledWidth, scaledHeight))

	// Optimization: Pre-calculate scale factors
	scaleX := float32(width) / float32(scaledWidth)
	scaleY := float32(height) / float32(scaledHeight)

	// Optimization: Check if color tint is identity (no change)
	hasColorTint := layer.Color.R != 255 || layer.Color.G != 255 ||
		layer.Color.B != 255 || layer.Color.A != 255

	// Optimization: Direct pixel access via Pix slice for better performance
	srcPix := src.Pix
	dstPix := scaled.Pix
	srcStride := src.Stride
	dstStride := scaled.Stride

	for y := 0; y < scaledHeight; y++ {
		for x := 0; x < scaledWidth; x++ {
			// Map to source coordinates (scale)
			srcX := int(float32(x) * scaleX)
			srcY := int(float32(y) * scaleY)

			// Apply mirror
			if layer.Mirror {
				srcX = width - 1 - srcX
			}

			// Get source pixel via direct slice access (faster than RGBAAt)
			if srcX >= 0 && srcX < width && srcY >= 0 && srcY < height {
				srcOffset := (srcY+bounds.Min.Y)*srcStride + (srcX+bounds.Min.X)*4
				dstOffset := y*dstStride + x*4

				if hasColorTint {
					// Apply color tint
					dstPix[dstOffset+0] = uint8((uint16(srcPix[srcOffset+0]) * uint16(layer.Color.R)) / 255)
					dstPix[dstOffset+1] = uint8((uint16(srcPix[srcOffset+1]) * uint16(layer.Color.G)) / 255)
					dstPix[dstOffset+2] = uint8((uint16(srcPix[srcOffset+2]) * uint16(layer.Color.B)) / 255)
					dstPix[dstOffset+3] = uint8((uint16(srcPix[srcOffset+3]) * uint16(layer.Color.A)) / 255)
				} else {
					// Fast copy without tint
					dstPix[dstOffset+0] = srcPix[srcOffset+0]
					dstPix[dstOffset+1] = srcPix[srcOffset+1]
					dstPix[dstOffset+2] = srcPix[srcOffset+2]
					dstPix[dstOffset+3] = srcPix[srcOffset+3]
				}
			}
		}
	}

	// Apply rotation if needed
	if layer.Rotation != 0 {
		return applyRotation(scaled, layer.Rotation)
	}

	return scaled
}

// applyRotation rotates an image by the specified angle (in degrees)
func applyRotation(src *image.RGBA, angleDegrees int32) *image.RGBA {
	if angleDegrees == 0 {
		return src
	}

	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Convert angle to radians
	angleRad := float64(angleDegrees) * math.Pi / 180.0
	cosA := math.Cos(angleRad)
	sinA := math.Sin(angleRad)

	// Calculate rotated bounding box
	corners := [][2]float64{
		{0, 0},
		{float64(width), 0},
		{0, float64(height)},
		{float64(width), float64(height)},
	}

	minX, minY := math.MaxFloat64, math.MaxFloat64
	maxX, maxY := -math.MaxFloat64, -math.MaxFloat64

	for _, corner := range corners {
		x := corner[0]*cosA - corner[1]*sinA
		y := corner[0]*sinA + corner[1]*cosA

		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x)
		maxY = math.Max(maxY, y)
	}

	// Create output image with new dimensions
	newWidth := int(math.Ceil(maxX - minX))
	newHeight := int(math.Ceil(maxY - minY))

	if newWidth <= 0 {
		newWidth = 1
	}
	if newHeight <= 0 {
		newHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// Center of rotation
	centerX := float64(width) / 2.0
	centerY := float64(height) / 2.0
	dstCenterX := float64(newWidth) / 2.0
	dstCenterY := float64(newHeight) / 2.0

	// Rotate pixels using inverse transformation
	for dy := 0; dy < newHeight; dy++ {
		for dx := 0; dx < newWidth; dx++ {
			// Translate to center
			x := float64(dx) - dstCenterX
			y := float64(dy) - dstCenterY

			// Apply inverse rotation
			srcX := x*cosA + y*sinA + centerX
			srcY := -x*sinA + y*cosA + centerY

			// Check bounds and sample
			sx := int(srcX)
			sy := int(srcY)

			if sx >= 0 && sx < width && sy >= 0 && sy < height {
				dst.SetRGBA(dx, dy, src.RGBAAt(sx, sy))
			}
		}
	}

	return dst
}
