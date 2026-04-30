package engine

import (
	"image"
	"time"
)

type Stats struct {
	Duration      time.Duration
	PointsPlotted uint64
}

type Logger interface {
	Printf(format string, args ...any)
}

type ResultImage = image.Image
