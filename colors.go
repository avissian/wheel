package wheel

import (
	"image/color"
	"math"
)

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
	goldenAngle := 137.508

	for i := 0; i < n; i++ {
		hue := math.Mod(float64(i)*goldenAngle, 360)

		// Чередуем светлость, чтобы даже близкие оттенки отличались.
		lightness := 0.60
		if i%2 == 1 {
			lightness = 0.72
		}

		colors[i] = hslToRGB(hue, 0.65, lightness)
	}

	return colors
}

// buildPalette собирает палитру GIF из цветов секторов + системных цветов.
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

	// Промежуточные оттенки для сглаживания краёв секторов.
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
