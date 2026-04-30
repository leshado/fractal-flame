package affine

import "math"


func ColorFromHSL(hue, saturation, lightness float64) Color {
	chroma := (1.0 - math.Abs(2.0*lightness-1.0)) * saturation
	scaledHue := hue * 6.0
	x := chroma * (1.0 - math.Abs(math.Mod(scaledHue, 2.0)-1.0))

	r1, g1, b1 := 0.0, 0.0, 0.0
	switch {
	case scaledHue < 1.0:
		r1, g1, b1 = chroma, x, 0.0
	case scaledHue < 2.0:
		r1, g1, b1 = x, chroma, 0.0
	case scaledHue < 3.0:
		r1, g1, b1 = 0.0, chroma, x
	case scaledHue < 4.0:
		r1, g1, b1 = 0.0, x, chroma
	case scaledHue < 5.0:
		r1, g1, b1 = x, 0.0, chroma
	default:
		r1, g1, b1 = chroma, 0.0, x
	}

	m := lightness - chroma/2.0
	return Color{R: r1 + m, G: g1 + m, B: b1 + m}
}
