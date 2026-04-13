// wheel.go
package wheel

import (
	"image"
	"image/color"
	"image/gif"
	"math"
	"math/rand"
	"os"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	imgSize     = 500
	margin      = 30
	centerR     = 25
	fontSize    = 22.0
	totalFrames = 60
	fullSpins   = 5
	weightBase  = 3 // базовый сдвиг: w = 1/(hits+base), не даёт весу обнулиться
)

// Participant — участник колеса с историей выпадений.
type Participant struct {
	Label string
	Hits  int
}

func computeWeights(items []Participant) []float64 {
	weights := make([]float64, len(items))
	for i, p := range items {
		weights[i] = 1.0 / float64(p.Hits+weightBase)
	}
	return weights
}

func weightedRandom(weights []float64) int {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	r := rand.Float64() * total
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return i
		}
	}
	return len(weights) - 1
}

// hslToRGB конвертирует HSL (h: 0-360, s: 0-1, l: 0-1) в color.RGBA.
func hslToRGB(h, s, l float64) color.RGBA {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}

	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return color.RGBA{
		R: uint8(math.Round((r + m) * 255)),
		G: uint8(math.Round((g + m) * 255)),
		B: uint8(math.Round((b + m) * 255)),
		A: 0xFF,
	}
}

// generateColors создаёт n гарантированно различных цветов.
// Используем золотой угол (~137.5°) для максимального контраста соседей.
func generateColors(n int) []color.RGBA {
	colors := make([]color.RGBA, n)

	// Золотой угол — соседние цвета максимально далеки на цветовом круге
	goldenAngle := 137.508

	for i := 0; i < n; i++ {
		hue := math.Mod(float64(i)*goldenAngle, 360)

		// Чередуем светлость чтобы даже близкие оттенки отличались
		lightness := 0.60
		if i%2 == 1 {
			lightness = 0.72
		}

		colors[i] = hslToRGB(hue, 0.65, lightness)
	}

	return colors
}

// GenerateWheel генерирует анимацию колеса и возвращает победителя и GIF в памяти.
func GenerateWheel(items []Participant) (winner string, anim *gif.GIF, err error) {
	n := len(items)
	if n == 0 {
		return "", nil, nil
	}

	// Вычисляем веса и угловые размеры секторов
	weights := computeWeights(items)
	totalWeight := 0.0
	for _, w := range weights {
		totalWeight += w
	}
	sectorAngles := make([]float64, n)
	cumAngles := make([]float64, n)
	cum := 0.0
	for i, w := range weights {
		cumAngles[i] = cum
		sectorAngles[i] = w / totalWeight * 360.0
		cum += sectorAngles[i]
	}

	winnerIdx := weightedRandom(weights)
	finalAngle := 360.0*fullSpins + cumAngles[winnerIdx] + sectorAngles[winnerIdx]/2.0

	// Генерируем ровно столько цветов, сколько секторов
	sectorColors := generateColors(n)

	f, err := truetype.Parse(goregular.TTF)
	if err != nil {
		return "", nil, err
	}
	face := truetype.NewFace(f, &truetype.Options{Size: fontSize})

	wheelR := float64(imgSize)/2.0 - margin
	cx := float64(imgSize) / 2.0
	cy := float64(imgSize) / 2.0

	anim = &gif.GIF{}
	palette := buildPalette(sectorColors)

	for frame := 0; frame < totalFrames; frame++ {
		t := float64(frame) / float64(totalFrames-1)
		ease := 1.0 - math.Pow(1.0-t, 3)
		angle := finalAngle * ease

		dc := gg.NewContext(imgSize, imgSize)
		dc.SetFontFace(face)

		dc.SetHexColor("#2C3E50")
		dc.Clear()

		// Секторы
		for i := 0; i < n; i++ {
			startDeg := cumAngles[i] - angle - 90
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

		// Текст
		for i, item := range items {
			startDeg := cumAngles[i] - angle - 90
			midDeg := startDeg + sectorAngles[i]/2.0
			midRad := gg.Radians(midDeg)

			tw, _ := dc.MeasureString(item.Label)

			rInner := float64(centerR) + 10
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

		// Центральный круг
		dc.DrawCircle(cx, cy, float64(centerR))
		dc.SetColor(color.White)
		dc.FillPreserve()
		dc.SetHexColor("#333333")
		dc.SetLineWidth(2)
		dc.Stroke()

		// Стрелка
		arrowY := float64(margin) - 5
		dc.NewSubPath()
		dc.MoveTo(cx-15, arrowY-18)
		dc.LineTo(cx+15, arrowY-18)
		dc.LineTo(cx, arrowY+15)
		dc.ClosePath()
		dc.SetColor(color.RGBA{0xFF, 0x00, 0x00, 0xFF})
		dc.FillPreserve()
		dc.SetColor(color.White)
		dc.SetLineWidth(2)
		dc.Stroke()

		palettedImg := imageToPaletted(dc.Image(), palette)
		anim.Image = append(anim.Image, palettedImg)

		delay := 5
		if frame == totalFrames-1 {
			delay = 200
		}
		anim.Delay = append(anim.Delay, delay)
	}

	anim.LoopCount = 0

	return items[winnerIdx].Label, anim, nil
}

// GenerateWheelGIF — удобная обёртка: генерирует колесо и сохраняет GIF в файл.
func GenerateWheelGIF(items []Participant, filename string) (winner string, err error) {
	winner, anim, err := GenerateWheel(items)
	if err != nil {
		return "", err
	}

	file, err := os.Create(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if err := gif.EncodeAll(file, anim); err != nil {
		return "", err
	}

	return winner, nil
}

func buildPalette(sectorColors []color.RGBA) color.Palette {
	palette := color.Palette{
		color.RGBA{0x2C, 0x3E, 0x50, 0xFF}, // фон
		color.White,
		color.Black,
		color.RGBA{0xFF, 0x00, 0x00, 0xFF}, // стрелка
		color.RGBA{0x33, 0x33, 0x33, 0xFF}, // обводка
	}

	for _, c := range sectorColors {
		palette = append(palette, c)
	}

	// Промежуточные оттенки для сглаживания
	bg := color.RGBA{0x2C, 0x3E, 0x50, 0xFF}
	steps := min((256-len(palette))/len(sectorColors), 16)
	if steps < 2 {
		steps = 2
	}

	for _, c := range sectorColors {
		for s := 1; s < steps; s++ {
			t := float64(s) / float64(steps)
			mixed := color.RGBA{
				R: uint8(float64(c.R)*t + float64(bg.R)*(1-t)),
				G: uint8(float64(c.G)*t + float64(bg.G)*(1-t)),
				B: uint8(float64(c.B)*t + float64(bg.B)*(1-t)),
				A: 0xFF,
			}
			palette = append(palette, mixed)
		}
		if len(palette) >= 250 {
			break
		}
	}

	return palette
}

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
