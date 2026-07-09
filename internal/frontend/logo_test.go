package frontend

import (
	"image"
	"math"
	"testing"
)

func TestKoruLogoLayoutFitsAndCenters(t *testing.T) {
	rect := image.Rect(12, 18, 78, 112)
	strokePoints, fillPoints, stroke, ok := koruLogoLayout(rect)
	if !ok {
		t.Fatal("logo layout failed")
	}
	if len(strokePoints) != len(koruLogoStrokeSource) {
		t.Fatalf("stroke point count = %d, want %d", len(strokePoints), len(koruLogoStrokeSource))
	}
	if len(fillPoints) != len(koruLogoFillSource) {
		t.Fatalf("fill point count = %d, want %d", len(fillPoints), len(koruLogoFillSource))
	}
	if stroke <= 0 {
		t.Fatalf("stroke = %.3f, want positive", stroke)
	}

	half := stroke / 2
	minX, maxX := strokePoints[0].X-half, strokePoints[0].X+half
	minY, maxY := strokePoints[0].Y-half, strokePoints[0].Y+half
	for _, point := range strokePoints[1:] {
		minX = min32(minX, point.X-half)
		maxX = max32(maxX, point.X+half)
		minY = min32(minY, point.Y-half)
		maxY = max32(maxY, point.Y+half)
	}
	for _, point := range fillPoints {
		minX = min32(minX, point.X)
		maxX = max32(maxX, point.X)
		minY = min32(minY, point.Y)
		maxY = max32(maxY, point.Y)
	}

	if minX < float32(rect.Min.X)-0.01 || maxX > float32(rect.Max.X)+0.01 {
		t.Fatalf("logo x bounds %.2f..%.2f outside %v", minX, maxX, rect)
	}
	if minY < float32(rect.Min.Y)-0.01 || maxY > float32(rect.Max.Y)+0.01 {
		t.Fatalf("logo y bounds %.2f..%.2f outside %v", minY, maxY, rect)
	}

	logoCX := float64(minX+maxX) / 2
	logoCY := float64(minY+maxY) / 2
	rectCX := float64(rect.Min.X+rect.Max.X) / 2
	rectCY := float64(rect.Min.Y+rect.Max.Y) / 2
	if math.Abs(logoCX-rectCX) > 0.01 || math.Abs(logoCY-rectCY) > 0.01 {
		t.Fatalf("logo center %.2f, %.2f; want %.2f, %.2f", logoCX, logoCY, rectCX, rectCY)
	}
}

func min32(a, b float32) float32 {
	if b < a {
		return b
	}
	return a
}

func max32(a, b float32) float32 {
	if b > a {
		return b
	}
	return a
}
