package render

import (
	"image"
	"image/color"
	"math"

	"fractal-flame/internal/affine"
)

type Buffer struct {
	Width  int
	Height int
	View   Viewport
	Hits   []uint64
	R      []float64
	G      []float64
	B      []float64
}


func NewBufferWithViewport(width, height int, view Viewport) *Buffer {
	sz := width * height
	return &Buffer{
		Width:  width,
		Height: height,
		View:   view,
		Hits:   make([]uint64, sz),
		R:      make([]float64, sz),
		G:      make([]float64, sz),
		B:      make([]float64, sz),
	}
}

func (b *Buffer) AddPoint(p affine.Point, c affine.Color) bool {
	x := b.View.XToPixel(p.X, b.Width)
	y := b.View.YToPixel(p.Y, b.Height)
	if x < 0 || x >= b.Width || y < 0 || y >= b.Height {
		return false
	}
	idx := y*b.Width + x
	b.Hits[idx]++
	b.R[idx] += c.R
	b.G[idx] += c.G
	b.B[idx] += c.B
	return true
}

func (b *Buffer) Merge(other *Buffer) {
	for i := range b.Hits {
		b.Hits[i] += other.Hits[i]
		b.R[i] += other.R[i]
		b.G[i] += other.G[i]
		b.B[i] += other.B[i]
	}
}

func (b *Buffer) PointsPlotted() uint64 {
	var sum uint64
	for _, v := range b.Hits {
		sum += v
	}
	return sum
}

func (b *Buffer) ToImage(gamma float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, b.Width, b.Height))
	if gamma <= 0 {
		gamma = 2.2
	}

	maxHit := uint64(0)
	for _, h := range b.Hits {
		if h > maxHit {
			maxHit = h
		}
	}
	if maxHit == 0 {
		return img
	}
	logMax := math.Log(float64(maxHit) + 1)

	for y := 0; y < b.Height; y++ {
		for x := 0; x < b.Width; x++ {
			idx := y*b.Width + x
			h := b.Hits[idx]
			if h == 0 {
				continue
			}
			d := math.Log(float64(h)+1) / logMax
			intensity := math.Pow(d, 1.0/gamma)
			inv := 1.0 / float64(h)
			r := clamp8(255 * b.R[idx] * inv * intensity)
			g := clamp8(255 * b.G[idx] * inv * intensity)
			bl := clamp8(255 * b.B[idx] * inv * intensity)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: bl, A: 255})
		}
	}
	return img
}

func (b *Buffer) ToImageWithBackground(gamma float64, transparent bool) *image.NRGBA {
	img := b.ToImage(gamma)
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			idx := y*b.Width + x
			if b.Hits[idx] == 0 {
				o := img.PixOffset(x, y)
				if transparent {
					img.Pix[o+3] = 0
				} else {
					img.Pix[o+0] = 0
					img.Pix[o+1] = 0
					img.Pix[o+2] = 0
					img.Pix[o+3] = 255
				}
			} else if !transparent {
				o := img.PixOffset(x, y)
				img.Pix[o+3] = 255
			}
		}
	}
	return img
}

func clamp8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
