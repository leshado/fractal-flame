package affine

type Point struct {
	X float64
	Y float64
}

type Params struct {
	A float64
	B float64
	C float64
	D float64
	E float64
	F float64
}

type Transform struct {
	Params Params
	Color  Color
}

type Color struct {
	R float64
	G float64
	B float64
}

func (t Transform) Apply(p Point) Point {
	return Point{
		X: t.Params.A*p.X + t.Params.B*p.Y + t.Params.C,
		Y: t.Params.D*p.X + t.Params.E*p.Y + t.Params.F,
	}
}

func MixColor(current, next Color) Color {
	return Color{
		R: 0.5*current.R + 0.5*next.R,
		G: 0.5*current.G + 0.5*next.G,
		B: 0.5*current.B + 0.5*next.B,
	}
}
