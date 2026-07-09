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
	koruLogoStroke = float32(39.992)
	koruLogoTX     = float32(226.2085)
	koruLogoTY     = float32(752.9703)
)

var koruLogoSource = []f32.Point{
	{X: -0.00146875, Y: 0.00155},
	{X: -0.00146875, Y: 349.853112},
	{X: 333.826656, Y: 714.442956},
	{X: 627.584469, Y: 377.618737},
	{X: 627.584469, Y: 36.017175},
	{X: 333.826656, Y: -288.502356},
	{X: 52.803219, Y: 7.899987},
	{X: 52.803219, Y: 316.524987},
	{X: 334.432125, Y: 634.146081},
	{X: 576.9165, Y: 354.692956},
	{X: 576.9165, Y: 58.087487},
	{X: 333.631344, Y: -209.861731},
	{X: 104.928219, Y: 31.146081},
	{X: 104.928219, Y: 289.009362},
	{X: 336.904781, Y: 543.673425},
	{X: 525.619625, Y: 332.649987},
	{X: 525.619625, Y: 80.743737},
	{X: 334.549313, Y: -130.400794},
	{X: 158.256344, Y: 54.62655},
	{X: 158.256344, Y: 263.942956},
	{X: 339.357906, Y: 459.927331},
	{X: 475.357906, Y: 310.931237},
	{X: 475.357906, Y: 103.892175},
	{X: 334.639156, Y: -48.490638},
	{X: 211.912594, Y: 80.388269},
	{X: 211.912594, Y: 242.7203},
	{X: 338.389156, Y: 378.427331},
	{X: 423.982906, Y: 283.607019},
	{X: 423.982906, Y: 125.036706},
	{X: 333.326656, Y: 31.306237},
	{X: 265.432125, Y: 102.278894},
	{X: 265.432125, Y: 220.298425},
	{X: 339.479, Y: 300.50155},
	{X: 371.729, Y: 265.177331},
	{X: 371.729, Y: 145.5328},
	{X: 321.107906, Y: 94.915612},
}

func drawKoruLogo(gtx layout.Context, rect image.Rectangle, col color.NRGBA) {
	points, stroke, ok := koruLogoLayout(rect)
	if !ok {
		return
	}
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(points[0])
	for _, point := range points[1:] {
		path.LineTo(point)
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{
		Path:  path.End(),
		Width: stroke,
	}.Op())
}

func koruLogoLayout(rect image.Rectangle) ([]f32.Point, float32, bool) {
	if rect.Dx() <= 0 || rect.Dy() <= 0 || len(koruLogoSource) == 0 {
		return nil, 0, false
	}

	first := koruLogoViewPoint(koruLogoSource[0])
	minX, maxX := first.X, first.X
	minY, maxY := first.Y, first.Y
	for _, source := range koruLogoSource[1:] {
		point := koruLogoViewPoint(source)
		if point.X < minX {
			minX = point.X
		}
		if point.X > maxX {
			maxX = point.X
		}
		if point.Y < minY {
			minY = point.Y
		}
		if point.Y > maxY {
			maxY = point.Y
		}
	}

	visualW := maxX - minX + koruLogoStroke
	visualH := maxY - minY + koruLogoStroke
	if visualW <= 0 || visualH <= 0 {
		return nil, 0, false
	}
	scaleX := float32(rect.Dx()) / visualW
	scaleY := float32(rect.Dy()) / visualH
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}
	stroke := koruLogoStroke * scale
	originX := float32(rect.Min.X) + (float32(rect.Dx())-visualW*scale)/2 - (minX-koruLogoStroke/2)*scale
	originY := float32(rect.Min.Y) + (float32(rect.Dy())-visualH*scale)/2 - (minY-koruLogoStroke/2)*scale

	points := make([]f32.Point, len(koruLogoSource))
	for i, source := range koruLogoSource {
		point := koruLogoViewPoint(source)
		points[i] = f32.Pt(point.X*scale+originX, point.Y*scale+originY)
	}
	return points, stroke, true
}

func koruLogoViewPoint(source f32.Point) f32.Point {
	return f32.Pt(source.X+koruLogoTX, -source.Y+koruLogoTY)
}
