package act

import (
	"fmt"
	"image"
	"image/color"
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
	newWidth := int(float64(width) * math.Abs(float64(layer.ScaleX)))
	newHeight := int(float64(height) * math.Abs(float64(layer.ScaleY)))

	if newWidth == 0 {
		newWidth = 1
	}
	if newHeight == 0 {
		newHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// Apply transformations pixel by pixel
	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			// Map to source coordinates (scale)
			srcX := int(float32(x) / float32(newWidth) * float32(width))
			srcY := int(float32(y) / float32(newHeight) * float32(height))

			// Apply mirror
			if layer.Mirror {
				srcX = width - 1 - srcX
			}

			// Get source pixel
			if srcX >= 0 && srcX < width && srcY >= 0 && srcY < height {
				srcColor := src.RGBAAt(bounds.Min.X+srcX, bounds.Min.Y+srcY)

				// Apply color tint
				r := uint8((uint16(srcColor.R) * uint16(layer.Color.R)) / 255)
				g := uint8((uint16(srcColor.G) * uint16(layer.Color.G)) / 255)
				b := uint8((uint16(srcColor.B) * uint16(layer.Color.B)) / 255)
				a := uint8((uint16(srcColor.A) * uint16(layer.Color.A)) / 255)

				dst.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: a})
			}
		}
	}

	// TODO: Implement rotation (requires more complex matrix transformation)
	// For now, rotation is not applied

	return dst
}
