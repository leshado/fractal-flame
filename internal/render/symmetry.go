package render

import (
	"math"

	"fractal-flame/internal/affine"
)


func ForEachRotationalCopy(p affine.Point, level int, fn func(affine.Point)) {
	if level <= 1 {
		fn(p)
		return
	}
	for i := 0; i < level; i++ {
		a := 2 * math.Pi * float64(i) / float64(level)
		ca := math.Cos(a)
		sa := math.Sin(a)
		fn(affine.Point{X: p.X*ca - p.Y*sa, Y: p.X*sa + p.Y*ca})
	}
}
