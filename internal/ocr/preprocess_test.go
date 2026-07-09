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

func TestPrepareForOCRNormalizesAndScales(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 20, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			img.SetGray(x, y, color.Gray{Y: 220})
		}
	}
	for x := 4; x < 16; x++ {
		img.SetGray(x, 10, color.Gray{Y: 80})
	}

	got, ok := PrepareForOCR(img, true).(*image.Gray)
	if !ok {
		t.Fatalf("PrepareForOCR returned %T, want *image.Gray", got)
	}
	if got.Rect.Dx() <= img.Rect.Dx() || got.Rect.Dy() <= img.Rect.Dy() {
		t.Fatalf("prepared size = %v, want larger than %v", got.Rect.Size(), img.Rect.Size())
	}
	if got.GrayAt(15, 30).Y != 0 {
		t.Fatalf("dark text pixel = %d, want 0", got.GrayAt(15, 30).Y)
	}
}
