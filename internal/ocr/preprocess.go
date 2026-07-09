package ocr

import (
	"image"
	"image/color"
)

const maxGrayValue = 255

func PrepareForOCR(img image.Image, binarize bool) image.Image {
	if img == nil {
		return nil
	}
	enhanced := normalizeContrastGray(img)
	if !binarize {
		return upscaleGrayForOCR(enhanced)
	}
	return upscaleGrayForOCR(cleanBinary(BinarizeOtsu(enhanced)))
}

func OtsuThreshold(img image.Image) uint8 {
	histogram := grayscaleHistogram(img)
	total := 0
	sum := 0
	for value, count := range histogram {
		total += count
		sum += value * count
	}

	if total == 0 {
		return 0
	}

	var (
		backgroundWeight int
		backgroundSum    int
		bestThreshold    int
		bestVariance     float64
	)

	for threshold, count := range histogram {
		backgroundWeight += count
		if backgroundWeight == 0 {
			continue
		}

		foregroundWeight := total - backgroundWeight
		if foregroundWeight == 0 {
			break
		}

		backgroundSum += threshold * count
		backgroundMean := float64(backgroundSum) / float64(backgroundWeight)
		foregroundMean := float64(sum-backgroundSum) / float64(foregroundWeight)

		diff := backgroundMean - foregroundMean
		variance := float64(backgroundWeight) * float64(foregroundWeight) * diff * diff
		if variance > bestVariance {
			bestVariance = variance
			bestThreshold = threshold
		}
	}

	return uint8(bestThreshold)
}

func BinarizeOtsu(img image.Image) *image.Gray {
	threshold := OtsuThreshold(img)
	bounds := img.Bounds()
	out := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			if gray.Y > threshold {
				out.SetGray(x, y, color.Gray{Y: maxGrayValue})
				continue
			}
			out.SetGray(x, y, color.Gray{Y: 0})
		}
	}

	return out
}

func normalizeContrastGray(img image.Image) *image.Gray {
	bounds := img.Bounds()
	out := image.NewGray(bounds)
	histogram := grayscaleHistogram(img)
	total := 0
	for _, count := range histogram {
		total += count
	}
	if total == 0 {
		return out
	}

	low := percentileGray(histogram, total/100)
	high := percentileGray(histogram, total-total/100)
	if high <= low {
		low = 0
		high = maxGrayValue
	}
	span := int(high - low)
	if span <= 0 {
		span = maxGrayValue
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray := color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y
			value := 0
			switch {
			case gray <= low:
				value = 0
			case gray >= high:
				value = maxGrayValue
			default:
				value = int(gray-low) * maxGrayValue / span
			}
			out.SetGray(x, y, color.Gray{Y: uint8(value)})
		}
	}
	return out
}

func percentileGray(histogram [256]int, target int) uint8 {
	if target <= 0 {
		target = 1
	}
	seen := 0
	for value, count := range histogram {
		seen += count
		if seen >= target {
			return uint8(value)
		}
	}
	return maxGrayValue
}

func upscaleGrayForOCR(img *image.Gray) *image.Gray {
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	scale := ocrScale(width, height)
	if scale <= 1 {
		return img
	}

	out := image.NewGray(image.Rect(0, 0, width*scale, height*scale))
	for y := 0; y < out.Rect.Dy(); y++ {
		srcY := bounds.Min.Y + y/scale
		for x := 0; x < out.Rect.Dx(); x++ {
			srcX := bounds.Min.X + x/scale
			out.SetGray(x, y, img.GrayAt(srcX, srcY))
		}
	}
	return out
}

func ocrScale(width, height int) int {
	if width <= 0 || height <= 0 {
		return 1
	}
	minSide := width
	maxSide := height
	if height < minSide {
		minSide = height
	}
	if width > maxSide {
		maxSide = width
	}

	scale := 1
	for scale < 3 && minSide*scale < 1200 && maxSide*scale < 5200 {
		scale++
	}
	return scale
}

func cleanBinary(img *image.Gray) *image.Gray {
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	out := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			blackNeighbors := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					nx := x + dx
					ny := y + dy
					if nx < bounds.Min.X || nx >= bounds.Max.X || ny < bounds.Min.Y || ny >= bounds.Max.Y {
						continue
					}
					if img.GrayAt(nx, ny).Y < 128 {
						blackNeighbors++
					}
				}
			}
			currentBlack := img.GrayAt(x, y).Y < 128
			switch {
			case currentBlack && blackNeighbors <= 1:
				out.SetGray(x, y, color.Gray{Y: maxGrayValue})
			case !currentBlack && blackNeighbors >= 7:
				out.SetGray(x, y, color.Gray{Y: 0})
			case currentBlack:
				out.SetGray(x, y, color.Gray{Y: 0})
			default:
				out.SetGray(x, y, color.Gray{Y: maxGrayValue})
			}
		}
	}
	return out
}

func grayscaleHistogram(img image.Image) [256]int {
	var histogram [256]int
	if img == nil {
		return histogram
	}

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			histogram[gray.Y]++
		}
	}

	return histogram
}
