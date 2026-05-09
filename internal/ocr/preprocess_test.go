package ocr

import (
	"image"
	"image/color"
	"testing"
)

func TestBinarizeOtsu(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 4, 1))
	img.SetGray(0, 0, color.Gray{Y: 0})
	img.SetGray(1, 0, color.Gray{Y: 20})
	img.SetGray(2, 0, color.Gray{Y: 220})
	img.SetGray(3, 0, color.Gray{Y: 255})

	got := BinarizeOtsu(img)

	if got.GrayAt(0, 0).Y != 0 {
		t.Fatalf("dark pixel = %d, want 0", got.GrayAt(0, 0).Y)
	}
	if got.GrayAt(1, 0).Y != 0 {
		t.Fatalf("dark-ish pixel = %d, want 0", got.GrayAt(1, 0).Y)
	}
	if got.GrayAt(2, 0).Y != 255 {
		t.Fatalf("light-ish pixel = %d, want 255", got.GrayAt(2, 0).Y)
	}
	if got.GrayAt(3, 0).Y != 255 {
		t.Fatalf("light pixel = %d, want 255", got.GrayAt(3, 0).Y)
	}
}
