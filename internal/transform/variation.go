package transform

import (
	"math"

	"fractal-flame/internal/affine"
)

type Variation interface {
	Name() string
	Apply(p affine.Point) affine.Point
}

type Linear struct{}

func (Linear) Name() string {
	return "linear"
}

func (Linear) Apply(p affine.Point) affine.Point {
	return p
}

type Sinusoidal struct{}

func (Sinusoidal) Name() string {
	return "sinusoidal"
}

func (Sinusoidal) Apply(p affine.Point) affine.Point {
	return affine.Point{X: math.Sin(p.X), Y: math.Sin(p.Y)}
}

type Spherical struct{}

func (Spherical) Name() string {
	return "spherical"
}

func (Spherical) Apply(p affine.Point) affine.Point {
	r2 := p.X*p.X + p.Y*p.Y
	if r2 == 0 {
		return p
	}
	return affine.Point{X: p.X / r2, Y: p.Y / r2}
}

type Swirl struct{}

func (Swirl) Name() string {
	return "swirl"
}

func (Swirl) Apply(p affine.Point) affine.Point {
	r2 := p.X*p.X + p.Y*p.Y
	sinR2 := math.Sin(r2)
	cosR2 := math.Cos(r2)
	return affine.Point{
		X: p.X*sinR2 - p.Y*cosR2,
		Y: p.X*cosR2 + p.Y*sinR2,
	}
}

type Horseshoe struct{}

func (Horseshoe) Name() string {
	return "horseshoe"
}

func (Horseshoe) Apply(p affine.Point) affine.Point {
	r := math.Hypot(p.X, p.Y)
	if r == 0 {
		return p
	}
	return affine.Point{
		X: (p.X - p.Y) * (p.X + p.Y) / r,
		Y: 2 * p.X * p.Y / r,
	}
}
