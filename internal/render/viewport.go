package render

import (
	"math"
	"sort"

	"fractal-flame/internal/affine"
)

type Viewport struct {
	MinX float64
	MaxX float64
	MinY float64
	MaxY float64
}

func DefaultViewport() Viewport {
	return Viewport{MinX: -1.5, MaxX: 1.5, MinY: -1.5, MaxY: 1.5}
}

func ViewportFromSamples(points []affine.Point) Viewport {
	if len(points) == 0 {
		return DefaultViewport()
	}

	xs := make([]float64, len(points))
	ys := make([]float64, len(points))
	for i, p := range points {
		xs[i] = p.X
		ys[i] = p.Y
	}
	sort.Float64s(xs)
	sort.Float64s(ys)

	xMin := quantile(xs, 0.01)
	xMax := quantile(xs, 0.99)
	yMin := quantile(ys, 0.01)
	yMax := quantile(ys, 0.99)

	maxAbs := maxAbs(xMin, xMax, yMin, yMax)
	extent := math.Max(1e-3, maxAbs*1.1)
	return Viewport{MinX: -extent, MaxX: extent, MinY: -extent, MaxY: extent}
}

func (v Viewport) XToPixel(x float64, width int) int {
	return int(math.Floor(((x-v.MinX)/(v.MaxX-v.MinX))*float64(width-1) + 1e-12))
}

func (v Viewport) YToPixel(y float64, height int) int {
	return height - 1 - int(math.Floor(((y-v.MinY)/(v.MaxY-v.MinY))*float64(height-1)+1e-12))
}

func quantile(values []float64, p float64) float64 {
	if len(values) < 20 {
		if p <= 0.5 {
			return values[0]
		}
		return values[len(values)-1]
	}
	idx := int(math.Floor(p * float64(len(values)-1)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(values) {
		idx = len(values) - 1
	}
	return values[idx]
}

func maxAbs(values ...float64) float64 {
	maxV := 0.0
	for _, v := range values {
		if math.Abs(v) > maxV {
			maxV = math.Abs(v)
		}
	}
	return maxV
}
