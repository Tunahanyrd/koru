package ocr

import (
	"image"
	"image/color"
)

const maxGrayValue = 255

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
