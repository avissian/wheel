// Package wheel генерирует анимированные GIF-колёса фортуны.
package wheel

import (
	"image/color"
	"image/gif"
	"math"
	"os"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
)

// GenerateWheel выбирает победителя и генерирует анимацию колеса в памяти.
func GenerateWheel(items []Participant, anim AnimationType) (winner string, g *gif.GIF, err error) {
	n := len(items)
	if n == 0 {
		return "", nil, nil
	}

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
	sectorColors := generateColors(n)
	palette := buildPalette(sectorColors)

	f, err := truetype.Parse(goregular.TTF)
	if err != nil {
		return "", nil, err
	}
	face := truetype.NewFace(f, &truetype.Options{Size: fontSize})

	wheelR := float64(imgSize)/2.0 - margin
	cx := float64(imgSize) / 2.0
	cy := float64(imgSize) / 2.0

	switch anim {
	case AnimInnerSpin:
		g = renderInnerSpin(items, sectorColors, palette, face,
			cumAngles, sectorAngles, winnerIdx, cx, cy, wheelR)
	case AnimSlotMachine:
		g = renderSlotMachine(items, sectorColors, palette, face, winnerIdx)
	default:
		g = renderClassic(items, sectorColors, palette, face,
			cumAngles, sectorAngles, winnerIdx, cx, cy, wheelR)
	}

	return items[winnerIdx].Label, g, nil
}

// GenerateWheelGIF генерирует колесо и сохраняет GIF в файл.
func GenerateWheelGIF(items []Participant, filename string, anim AnimationType) (winner string, err error) {
	winner, g, err := GenerateWheel(items, anim)
	if err != nil {
		return "", err
	}

	file, err := os.Create(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if err := gif.EncodeAll(file, g); err != nil {
		return "", err
	}

	return winner, nil
}

// renderClassic — классическая анимация: колесо вращается, стрелка сверху неподвижна.
func renderClassic(items []Participant, sectorColors []color.RGBA, palette color.Palette,
	face font.Face, cumAngles, sectorAngles []float64,
	winnerIdx int, cx, cy, wheelR float64) *gif.GIF {

	n := len(items)
	finalAngle := 360.0*fullSpins + cumAngles[winnerIdx] + sectorAngles[winnerIdx]/2.0

	g := &gif.GIF{}

	for frame := 0; frame < totalFrames; frame++ {
		t := float64(frame) / float64(totalFrames-1)
		ease := 1.0 - math.Pow(1.0-t, 3)
		angle := finalAngle * ease

		dc := gg.NewContext(imgSize, imgSize)
		dc.SetFontFace(face)
		dc.SetHexColor("#2C3E50")
		dc.Clear()

		drawSectors(dc, n, cumAngles, sectorAngles, sectorColors, cx, cy, wheelR, angle)
		drawLabels(dc, items, cumAngles, sectorAngles, cx, cy, float64(centerR), wheelR, angle)
		drawCenterCircle(dc, cx, cy, float64(centerR))
		drawFixedArrow(dc, cx)

		palettedImg := imageToPaletted(dc.Image(), palette)
		g.Image = append(g.Image, palettedImg)
		delay := 5
		if frame == totalFrames-1 {
			delay = 200
		}
		g.Delay = append(g.Delay, delay)
	}

	g.LoopCount = 0
	return g
}

// renderInnerSpin — колесо неподвижно, внутренний кружок с красной стрелкой вращается.
func renderInnerSpin(items []Participant, sectorColors []color.RGBA, palette color.Palette,
	face font.Face, cumAngles, sectorAngles []float64,
	winnerIdx int, cx, cy, wheelR float64) *gif.GIF {

	n := len(items)

	// Угол середины победного сектора в системе координат статичного колеса.
	// Секторы рисуются с -90° смещением (первый сектор начинается сверху).
	winnerMidDeg := cumAngles[winnerIdx] - 90 + sectorAngles[winnerIdx]/2.0
	winnerMidRad := gg.Radians(winnerMidDeg)

	// +π/2: остриё при 0 рисовано вдоль (0,−1), тогда как направление к сектору — (cos θ, sin θ).
	finalArrowAngle := 2*math.Pi*fullSpins + math.Pi/2 + winnerMidRad

	g := &gif.GIF{}

	for frame := 0; frame < totalFrames; frame++ {
		t := float64(frame) / float64(totalFrames-1)
		ease := 1.0 - math.Pow(1.0-t, 3)
		arrowAngle := finalArrowAngle * ease

		dc := gg.NewContext(imgSize, imgSize)
		dc.SetFontFace(face)
		dc.SetHexColor("#2C3E50")
		dc.Clear()

		// Колесо статично (wheelAngle = 0).
		drawSectors(dc, n, cumAngles, sectorAngles, sectorColors, cx, cy, wheelR, 0)
		drawLabels(dc, items, cumAngles, sectorAngles, cx, cy, float64(spinnerR), wheelR, 0)
		drawCenterCircle(dc, cx, cy, float64(spinnerR))
		drawRotatingArrow(dc, cx, cy, float64(spinnerR), arrowAngle)

		palettedImg := imageToPaletted(dc.Image(), palette)
		g.Image = append(g.Image, palettedImg)
		delay := 5
		if frame == totalFrames-1 {
			delay = 200
		}
		g.Delay = append(g.Delay, delay)
	}

	g.LoopCount = 0
	return g
}

// renderSlotMachine — барабан игрового автомата: участники прокручиваются вертикально,
// победитель останавливается в центральной (выделенной) строке.
func renderSlotMachine(items []Participant, sectorColors []color.RGBA, palette color.Palette,
	face font.Face, winnerIdx int) *gif.GIF {

	const (
		slotW       = 380 // ширина барабана
		itemH       = 60  // высота одной строки
		windowY     = 40  // отступ сверху до начала окна
		slotRepeats = 5   // сколько полных проходов по списку делает барабан
	)

	n := len(items)
	slotX := float64(imgSize-slotW) / 2
	visibleCount := (imgSize - 2*windowY) / itemH // сколько строк видно в окне (= 7)
	centerSlot := visibleCount / 2                 // индекс центральной строки (= 3)

	// Итоговая прокрутка (в пикселях): барабан прошёл slotRepeats полных кругов
	// и победитель встал точно по центру окна.
	posFinal := float64((slotRepeats*n + winnerIdx - centerSlot) * itemH)

	g := &gif.GIF{}

	for frame := 0; frame < totalFrames; frame++ {
		t := float64(frame) / float64(totalFrames-1)
		ease := 1.0 - math.Pow(1.0-t, 3)
		pos := posFinal * ease

		dc := gg.NewContext(imgSize, imgSize)
		dc.SetFontFace(face)
		dc.SetHexColor("#2C3E50")
		dc.Clear()

		topReelIdx := int(pos / itemH)
		yOffset := math.Mod(pos, itemH)

		// Рисуем видимые строки барабана (+1 снизу для плавности прокрутки).
		for vi := 0; vi <= visibleCount+1; vi++ {
			ri := topReelIdx + vi
			itemY := float64(windowY) - yOffset + float64(vi)*float64(itemH)
			isWinner := frame == totalFrames-1 && vi == centerSlot

			drawSlotItem(dc, slotX, itemY, slotW, itemH,
				items[ri%n].Label, sectorColors[ri%n], isWinner)
		}

		// Маскирующие полосы — перекрывают строки, вышедшие за пределы окна.
		dc.SetHexColor("#2C3E50")
		dc.DrawRectangle(0, 0, imgSize, windowY)
		dc.Fill()
		dc.DrawRectangle(0, float64(windowY+visibleCount*itemH), imgSize, windowY)
		dc.Fill()

		// Красная рамка вокруг центральной строки — целевая зона для победителя.
		centerY := float64(windowY + centerSlot*itemH)
		dc.SetColor(color.RGBA{R: 0xFF, A: 0xFF})
		dc.SetLineWidth(3)
		dc.DrawRectangle(slotX-2, centerY-2, slotW+4, float64(itemH)+4)
		dc.Stroke()

		// Белая рамка всего окна барабана.
		dc.SetColor(color.White)
		dc.SetLineWidth(2)
		dc.DrawRectangle(slotX, windowY, slotW, float64(visibleCount*itemH))
		dc.Stroke()

		palettedImg := imageToPaletted(dc.Image(), palette)
		g.Image = append(g.Image, palettedImg)
		delay := 5
		if frame == totalFrames-1 {
			delay = 200
		}
		g.Delay = append(g.Delay, delay)
	}

	g.LoopCount = 0
	return g
}
