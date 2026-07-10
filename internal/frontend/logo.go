package frontend

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Source artwork: Koru Logo.ai by @btdrws, converted from the PDF-compatible vector path.
const (
	koruLogoStroke = float32(77.372)
	koruLogoTX     = float32(257.2085)
	koruLogoTY     = float32(661.2248)
)

var koruLogoStrokeSource = []f32.Point{
	{X: -0.00146875, Y: -0.0017625},
	{X: -0.00146875, Y: 215.689644},
	{X: 302.826656, Y: 406.697456},
	{X: 596.584469, Y: 204.060737},
	{X: 596.584469, Y: -3.439263},
	{X: 302.826656, Y: -197.7127},
	{X: 96.912594, Y: -49.079888},
	{X: 93.928219, Y: 161.642769},
	{X: 301.420406, Y: 294.892769},
	{X: 503.619625, Y: 151.138862},
	{X: 502.619625, Y: 47.338081},
	{X: 305.549313, Y: -81.513481},
	{X: 191.064938, Y: -2.267388},
	{X: 190.064938, Y: 105.271675},
	{X: 299.2915, Y: 180.9748},
	{X: 402.842281, Y: 103.560737},
}

var koruLogoFillSource = []f32.Point{
	{X: 557.5, Y: 433.09375},
	{X: 704.15625, Y: 541},
	{X: 636.613281, Y: 588.402344},
	{X: 608.273438, Y: 525.316406},
}

func drawKoruLogo(gtx layout.Context, rect image.Rectangle, col color.NRGBA) {
	drawKoruLogoColors(gtx, rect, col, col)
}

func drawKoruLogoColors(gtx layout.Context, rect image.Rectangle, strokeColor, fillColor color.NRGBA) {
	strokePoints, fillPoints, stroke, ok := koruLogoLayout(rect)
	if !ok {
		return
	}
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(strokePoints[0])
	for _, point := range strokePoints[1:] {
		path.LineTo(point)
	}
	paint.FillShape(gtx.Ops, strokeColor, clip.Stroke{
		Path:  path.End(),
		Width: stroke,
	}.Op())

	if len(fillPoints) > 0 {
		var fill clip.Path
		fill.Begin(gtx.Ops)
		fill.MoveTo(fillPoints[0])
		for _, point := range fillPoints[1:] {
			fill.LineTo(point)
		}
		fill.Close()
		paint.FillShape(gtx.Ops, fillColor, clip.Outline{Path: fill.End()}.Op())
	}
}

func koruLogoLayout(rect image.Rectangle) ([]f32.Point, []f32.Point, float32, bool) {
	if rect.Dx() <= 0 || rect.Dy() <= 0 || len(koruLogoStrokeSource) == 0 {
		return nil, nil, 0, false
	}

	first := koruLogoStrokeViewPoint(koruLogoStrokeSource[0])
	halfStroke := koruLogoStroke / 2
	minX, maxX := first.X-halfStroke, first.X+halfStroke
	minY, maxY := first.Y-halfStroke, first.Y+halfStroke
	for _, source := range koruLogoStrokeSource[1:] {
		point := koruLogoStrokeViewPoint(source)
		minX = minFloat32(minX, point.X-halfStroke)
		maxX = maxFloat32(maxX, point.X+halfStroke)
		minY = minFloat32(minY, point.Y-halfStroke)
		maxY = maxFloat32(maxY, point.Y+halfStroke)
	}
	for _, point := range koruLogoFillSource {
		minX = minFloat32(minX, point.X)
		maxX = maxFloat32(maxX, point.X)
		minY = minFloat32(minY, point.Y)
		maxY = maxFloat32(maxY, point.Y)
	}

	visualW := maxX - minX
	visualH := maxY - minY
	if visualW <= 0 || visualH <= 0 {
		return nil, nil, 0, false
	}
	scaleX := float32(rect.Dx()) / visualW
	scaleY := float32(rect.Dy()) / visualH
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}
	stroke := koruLogoStroke * scale
	originX := float32(rect.Min.X) + (float32(rect.Dx())-visualW*scale)/2 - minX*scale
	originY := float32(rect.Min.Y) + (float32(rect.Dy())-visualH*scale)/2 - minY*scale

	strokePoints := make([]f32.Point, len(koruLogoStrokeSource))
	for i, source := range koruLogoStrokeSource {
		point := koruLogoStrokeViewPoint(source)
		strokePoints[i] = f32.Pt(point.X*scale+originX, point.Y*scale+originY)
	}
	fillPoints := make([]f32.Point, len(koruLogoFillSource))
	for i, point := range koruLogoFillSource {
		fillPoints[i] = f32.Pt(point.X*scale+originX, point.Y*scale+originY)
	}
	return strokePoints, fillPoints, stroke, true
}

func koruLogoStrokeViewPoint(source f32.Point) f32.Point {
	return f32.Pt(source.X+koruLogoTX, -source.Y+koruLogoTY)
}

func minFloat32(a, b float32) float32 {
	if b < a {
		return b
	}
	return a
}

func maxFloat32(a, b float32) float32 {
	if b > a {
		return b
	}
	return a
}
