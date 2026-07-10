package frontend

import (
	"image"
	"image/color"
	"math"
	"strings"

	"koru/internal/document"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"golang.org/x/image/math/fixed"
)

func fillRect(gtx layout.Context, rect image.Rectangle, col color.NRGBA) {
	defer clip.Rect(rect).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func strokeRect(gtx layout.Context, rect image.Rectangle, width int, col color.NRGBA) {
	strokeRRect(gtx, rect, 8, width, col)
}

func strokeRRect(gtx layout.Context, rect image.Rectangle, radius int, width int, col color.NRGBA) {
	r := clip.RRect{Rect: rect, SE: radius, SW: radius, NW: radius, NE: radius}
	paint.FillShape(gtx.Ops, col, clip.Stroke{
		Path:  r.Path(gtx.Ops),
		Width: float32(width),
	}.Op())
}

func fillRRect(gtx layout.Context, rect image.Rectangle, radius int, col color.NRGBA) {
	paint.FillShape(gtx.Ops, col, clip.RRect{
		Rect: rect,
		SE:   radius,
		SW:   radius,
		NW:   radius,
		NE:   radius,
	}.Op(gtx.Ops))
}

func insetRect(rect image.Rectangle, inset int) image.Rectangle {
	return image.Rect(rect.Min.X+inset, rect.Min.Y+inset, rect.Max.X-inset, rect.Max.Y-inset)
}

func interactiveBorder(gtx layout.Context, tag event.Tag, base color.NRGBA) (color.NRGBA, int) {
	if tag != nil && gtx.Focused(tag) {
		return palette.focus, 2
	}
	return base, 1
}

func drawLine(gtx layout.Context, from, to image.Point, width float32, col color.NRGBA) {
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(float32(from.X), float32(from.Y)))
	path.LineTo(f32.Pt(float32(to.X), float32(to.Y)))
	paint.FillShape(gtx.Ops, col, clip.Stroke{
		Path:  path.End(),
		Width: width,
	}.Op())
}

func drawStyledLine(gtx layout.Context, from, to image.Point, width float32, col color.NRGBA, pattern edgePattern) {
	switch pattern {
	case edgeDashed:
		drawSegmentedLine(gtx, from, to, width, col, 14, 9)
	case edgeDotted:
		drawSegmentedLine(gtx, from, to, width, col, 3, 8)
	default:
		drawLine(gtx, from, to, width, col)
	}
}

func drawSegmentedLine(gtx layout.Context, from, to image.Point, width float32, col color.NRGBA, dash, gap float64) {
	dx := float64(to.X - from.X)
	dy := float64(to.Y - from.Y)
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	ux := dx / length
	uy := dy / length
	for start := 0.0; start < length; start += dash + gap {
		end := math.Min(start+dash, length)
		p1 := image.Pt(from.X+int(ux*start), from.Y+int(uy*start))
		p2 := image.Pt(from.X+int(ux*end), from.Y+int(uy*end))
		drawLine(gtx, p1, p2, width, col)
	}
}

func label(gtx layout.Context, th *material.Theme, txt string, size unit.Sp, col color.NRGBA) layout.Dimensions {
	l := material.Label(th, size, txt)
	l.Color = col
	return l.Layout(gtx)
}

func labelAt(gtx layout.Context, th *material.Theme, x, y int, txt string, size unit.Sp, col color.NRGBA) {
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	label(gtx, th, txt, size, col)
}

func clippedLabelAt(gtx layout.Context, th *material.Theme, rect image.Rectangle, txt string, size unit.Sp, col color.NRGBA) {
	defer op.Offset(rect.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(rect.Size())
	clippedLabel(gtx, th, txt, size, col, 1)
}

func clippedLabel(gtx layout.Context, th *material.Theme, txt string, size unit.Sp, col color.NRGBA, maxLines int) layout.Dimensions {
	l := material.Label(th, size, txt)
	l.Color = col
	l.MaxLines = maxLines
	l.Alignment = text.Start
	return l.Layout(gtx)
}

func centerLabelAt(gtx layout.Context, th *material.Theme, rect image.Rectangle, txt string, size unit.Sp, col color.NRGBA) {
	labelAtInRect(gtx, th, rect, txt, size, col, text.Middle, 0)
}

func leftCenterLabelAt(gtx layout.Context, th *material.Theme, rect image.Rectangle, left int, txt string, size unit.Sp, col color.NRGBA) {
	labelAtInRect(gtx, th, rect, txt, size, col, text.Start, left)
}

func labelAtInRect(gtx layout.Context, th *material.Theme, rect image.Rectangle, txt string, size unit.Sp, col color.NRGBA, alignment text.Alignment, left int) {
	macro := op.Record(gtx.Ops)
	measure := gtx
	measure.Constraints.Min = image.Point{}
	measure.Constraints.Max = rect.Size()
	centered := material.Label(th, size, txt)
	centered.Color = col
	centered.MaxLines = 1
	centered.Alignment = alignment
	dims := centered.Layout(measure)
	call := macro.Stop()

	x := rect.Min.X + (rect.Dx()-dims.Size.X)/2
	if alignment == text.Start {
		x = rect.Min.X + left
	}
	y := rect.Min.Y + (rect.Dy()-dims.Size.Y)/2 - labelVisualCenterAdjustment(gtx, th, txt, size, rect.Dx(), dims.Size.Y)
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func labelVisualCenterAdjustment(gtx layout.Context, th *material.Theme, txt string, size unit.Sp, maxWidth, logicalHeight int) int {
	if th == nil || th.Shaper == nil || strings.TrimSpace(txt) == "" || logicalHeight <= 0 {
		return 0
	}
	style := material.Label(th, size, txt)
	th.Shaper.LayoutString(text.Parameters{
		Font:     style.Font,
		PxPerEm:  fixed.I(gtx.Sp(size)),
		MaxLines: 1,
		MaxWidth: maxWidth,
		MinWidth: 0,
		Locale:   gtx.Locale,
	}, txt)

	seen := false
	visualMinY := 0
	visualMaxY := 0
	logicalMinY := 0
	logicalMaxY := 0
	for glyph, ok := th.Shaper.NextGlyph(); ok; glyph, ok = th.Shaper.NextGlyph() {
		if glyph.Bounds.Min == glyph.Bounds.Max {
			continue
		}
		visualTop := int(glyph.Y) + glyph.Bounds.Min.Y.Floor()
		visualBottom := int(glyph.Y) + glyph.Bounds.Max.Y.Ceil()
		logicalTop := int(glyph.Y) - glyph.Ascent.Ceil()
		logicalBottom := int(glyph.Y) + glyph.Descent.Ceil()
		if !seen {
			seen = true
			visualMinY = visualTop
			visualMaxY = visualBottom
			logicalMinY = logicalTop
			logicalMaxY = logicalBottom
			continue
		}
		if visualTop < visualMinY {
			visualMinY = visualTop
		}
		if visualBottom > visualMaxY {
			visualMaxY = visualBottom
		}
		if logicalTop < logicalMinY {
			logicalMinY = logicalTop
		}
		if logicalBottom > logicalMaxY {
			logicalMaxY = logicalBottom
		}
	}
	if !seen {
		return 0
	}

	visualCenter := (visualMinY + visualMaxY) / 2
	logicalCenter := (logicalMinY + logicalMaxY) / 2
	adjust := visualCenter - logicalCenter
	limit := gtx.Dp(unit.Dp(5))
	if limit < 1 {
		limit = 1
	}
	if adjust > limit {
		return limit
	}
	if adjust < -limit {
		return -limit
	}
	return adjust
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	if max <= 1 {
		return value[:max]
	}
	return value[:max-1] + "..."
}

func edgeColor(kind document.GraphEdgeKind) color.NRGBA {
	switch kind {
	case document.GraphEdgeManual:
		return palette.manual
	case document.GraphEdgeSemantic:
		return palette.semantic
	default:
		return palette.shared
	}
}

type edgePattern int

const (
	edgeSolid edgePattern = iota
	edgeDashed
	edgeDotted
)

func edgePatternFor(kind document.GraphEdgeKind) edgePattern {
	switch kind {
	case document.GraphEdgeSharedTag:
		return edgeDashed
	case document.GraphEdgeSemantic:
		return edgeDotted
	default:
		return edgeSolid
	}
}

func mimeAccent(mimeType string) color.NRGBA {
	mimeType = strings.ToLower(mimeType)
	switch {
	case strings.Contains(mimeType, "pdf"):
		return palette.danger
	case strings.HasPrefix(mimeType, "image/"):
		return palette.info
	case strings.Contains(mimeType, "json"), strings.Contains(mimeType, "xml"), strings.Contains(mimeType, "yaml"):
		return palette.warn
	case strings.HasPrefix(mimeType, "text/"):
		return palette.accent
	default:
		return palette.semantic
	}
}

func softForAccent(col color.NRGBA) color.NRGBA {
	switch col {
	case palette.danger:
		return palette.dangerSoft
	case palette.info:
		return palette.infoSoft
	case palette.warn:
		return palette.warnSoft
	default:
		return palette.accentSoft
	}
}

func fileKindLabel(doc document.Document) string {
	mimeType := strings.ToLower(doc.MimeType)
	switch {
	case strings.Contains(mimeType, "pdf"):
		return "PDF"
	case strings.HasPrefix(mimeType, "image/"):
		return "IMG"
	case strings.Contains(mimeType, "json"):
		return "JSON"
	case strings.Contains(mimeType, "xml"):
		return "XML"
	case strings.Contains(mimeType, "yaml"):
		return "YML"
	case strings.HasPrefix(mimeType, "text/"):
		return "TXT"
	}
	if doc.Extension != "" {
		ext := strings.TrimPrefix(strings.ToUpper(doc.Extension), ".")
		return truncate(ext, 4)
	}
	return "DOC"
}

func statusColors(status document.Status) (color.NRGBA, color.NRGBA) {
	switch status {
	case document.StatusProcessing:
		return palette.warn, palette.warnSoft
	case document.StatusFailed, document.StatusCorrupt:
		return palette.danger, palette.dangerSoft
	default:
		return palette.success, palette.successSoft
	}
}
