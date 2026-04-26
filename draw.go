package wheel

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"
)

// drawSectors рисует секторы колеса, повёрнутого на wheelAngle градусов.
func drawSectors(dc *gg.Context, n int, cumAngles, sectorAngles []float64,
	sectorColors []color.RGBA, cx, cy, wheelR, wheelAngle float64) {

	for i := 0; i < n; i++ {
		startDeg := cumAngles[i] - wheelAngle - 90
		endDeg := startDeg + sectorAngles[i]
		startRad := gg.Radians(startDeg)
		endRad := gg.Radians(endDeg)

		dc.NewSubPath()
		dc.MoveTo(cx, cy)
		dc.DrawArc(cx, cy, wheelR, startRad, endRad)
		dc.ClosePath()
		dc.SetColor(sectorColors[i])
		dc.Fill()

		dc.NewSubPath()
		dc.MoveTo(cx, cy)
		dc.DrawArc(cx, cy, wheelR, startRad, endRad)
		dc.ClosePath()
		dc.SetColor(color.White)
		dc.SetLineWidth(2)
		dc.Stroke()
	}
}

// drawLabels рисует подписи секторов при заданном повороте колеса.
func drawLabels(dc *gg.Context, items []Participant, cumAngles, sectorAngles []float64,
	cx, cy, centerR, wheelR, wheelAngle float64) {

	for i, item := range items {
		startDeg := cumAngles[i] - wheelAngle - 90
		midDeg := startDeg + sectorAngles[i]/2.0
		midRad := gg.Radians(midDeg)

		tw, _ := dc.MeasureString(item.Label)

		rInner := centerR + 10
		rOuter := wheelR - 15
		available := rOuter - rInner
		rCenter := rInner + available/2.0

		scale := 1.0
		if tw > available {
			scale = available / tw
		}

		dc.Push()
		px := cx + rCenter*math.Cos(midRad)
		py := cy + rCenter*math.Sin(midRad)
		dc.Translate(px, py)
		dc.Rotate(midRad)
		dc.Scale(scale, scale)
		dc.SetColor(color.Black)
		dc.DrawStringAnchored(item.Label, 0, 0, 0.5, 0.35)
		dc.Pop()
	}
}

// drawCenterCircle рисует белый центральный кружок с тёмной обводкой.
func drawCenterCircle(dc *gg.Context, cx, cy, r float64) {
	dc.DrawCircle(cx, cy, r)
	dc.SetColor(color.White)
	dc.FillPreserve()
	dc.SetHexColor("#333333")
	dc.SetLineWidth(2)
	dc.Stroke()
}

// drawFixedArrow рисует красную стрелку-указатель сверху колеса (неподвижна).
func drawFixedArrow(dc *gg.Context, cx float64) {
	arrowY := float64(margin) - 5
	dc.NewSubPath()
	dc.MoveTo(cx-15, arrowY-18)
	dc.LineTo(cx+15, arrowY-18)
	dc.LineTo(cx, arrowY+15)
	dc.ClosePath()
	dc.SetColor(color.RGBA{R: 0xFF, A: 0xFF})
	dc.FillPreserve()
	dc.SetColor(color.White)
	dc.SetLineWidth(2)
	dc.Stroke()
}

// drawRotatingArrow рисует красную стрелку внутри спиннер-кружка,
// повёрнутую на arrowAngle радиан (0 = вверх).
func drawRotatingArrow(dc *gg.Context, cx, cy, r, arrowAngle float64) {
	dc.Push()
	dc.Translate(cx, cy)
	dc.Rotate(arrowAngle)

	// Стрелка: треугольник «вверх» внутри кружка.
	tip := -r + 6         // острие (вверх от центра)
	base := r * 0.35      // основание
	baseHalf := r * 0.30  // полуширина основания

	dc.NewSubPath()
	dc.MoveTo(0, tip)
	dc.LineTo(-baseHalf, base)
	dc.LineTo(baseHalf, base)
	dc.ClosePath()
	dc.SetColor(color.RGBA{R: 0xFF, A: 0xFF})
	dc.FillPreserve()
	dc.SetColor(color.White)
	dc.SetLineWidth(1.5)
	dc.Stroke()

	dc.Pop()
}

// drawSlotItem рисует одну строку барабана слот-машины.
// isWinner подсвечивает строку красной рамкой на последнем кадре.
func drawSlotItem(dc *gg.Context, x, y, w, h float64, label string, bg color.RGBA, isWinner bool) {
	const padX = 12.0

	dc.SetColor(bg)
	dc.DrawRectangle(x, y, w, h)
	dc.Fill()

	tw, _ := dc.MeasureString(label)
	available := w - 2*padX
	scale := 1.0
	if available > 0 && tw > available {
		scale = available / tw
	}

	dc.SetColor(color.Black)
	dc.Push()
	dc.Translate(x+w/2, y+h/2)
	dc.Scale(scale, scale)
	dc.DrawStringAnchored(label, 0, 0, 0.5, 0.35)
	dc.Pop()

	if isWinner {
		dc.SetColor(color.RGBA{R: 0xFF, A: 0xFF})
		dc.SetLineWidth(4)
	} else {
		dc.SetColor(color.White)
		dc.SetLineWidth(1)
	}
	dc.DrawRectangle(x, y, w, h)
	dc.Stroke()
}

// imageToPaletted конвертирует произвольное изображение в паллетированное.
func imageToPaletted(img image.Image, palette color.Palette) *image.Paletted {
	bounds := img.Bounds()
	palettedImg := image.NewPaletted(bounds, palette)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			palettedImg.Set(x, y, img.At(x, y))
		}
	}
	return palettedImg
}
