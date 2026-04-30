package engine

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sync/atomic"
	"time"

	"fractal-flame/internal/affine"
	"fractal-flame/internal/concurrency"
	"fractal-flame/internal/config"
	"fractal-flame/internal/render"
	"fractal-flame/internal/transform"
)

const burnInIterations = 20
const divergenceRadiusSquared = 1.0e6
const workerSeedBaseOffset int64 = 0xABCDEF

type Renderer struct {
	logger Logger
}

type weightedVariation struct {
	variation transform.Variation
	weight    float64
}

func NewRenderer(logger Logger) *Renderer {
	return &Renderer{logger: logger}
}

func (r *Renderer) Render(ctx context.Context, cfg config.Config) (ResultImage, Stats, error) {
	start := time.Now()

	transforms := make([]affine.Transform, len(cfg.AffineParams))
	for i, p := range cfg.AffineParams {
		hue := float64(i) / float64(len(cfg.AffineParams))
		transforms[i] = affine.Transform{
			Params: affine.Params{A: p.A, B: p.B, C: p.C, D: p.D, E: p.E, F: p.F},
			Color:  affine.ColorFromHSL(hue, 0.72, 0.55),
		}
	}

	variations, err := buildWeightedVariations(cfg.Functions)
	if err != nil {
		return nil, Stats{}, err
	}

	viewport, err := estimateViewport(ctx, cfg, transforms, variations)
	if err != nil {
		return nil, Stats{}, err
	}

	workerCount := cfg.Threads
	jobs := splitPinnedJobs(cfg.Iterations, workerCount)

	buffers := make([]*render.Buffer, workerCount)
	var done atomic.Int64

	stop := r.startProgressLogger(ctx, cfg.Iterations, &done, cfg.ProgressPeriod)
	defer stop()

	err = concurrency.RunPoolPinned(ctx, jobs, func(workerID int) concurrency.Worker {
		w := &flameWorker{
			buf:         render.NewBufferWithViewport(cfg.Width, cfg.Height, viewport),
			rng:         concurrency.NewWorkerRNG(int64(cfg.Seed)+workerSeedBaseOffset, workerID),
			affine:      transforms,
			variations:  variations,
			symmetry:    cfg.SymmetryLevel,
			done:        &done,
			workerColor: transforms[workerID%len(transforms)].Color,
		}
		buffers[workerID] = w.buf
		return w
	})
	if err != nil {
		return nil, Stats{}, err
	}

	final := render.NewBufferWithViewport(cfg.Width, cfg.Height, viewport)
	for _, buf := range buffers {
		if buf != nil {
			final.Merge(buf)
		}
	}

	transparent := cfg.Background == config.BackgroundTransparent
	img := final.ToImageWithBackground(2.2, transparent)
	stats := Stats{Duration: time.Since(start), PointsPlotted: final.PointsPlotted()}
	return img, stats, nil
}

type flameWorker struct {
	buf         *render.Buffer
	rng         *rand.Rand
	affine      []affine.Transform
	variations  []weightedVariation
	symmetry    int
	done        *atomic.Int64
	workerColor affine.Color
	collector   *[]affine.Point
}

func (w *flameWorker) Process(ctx context.Context, job concurrency.Job) error {
	p := affine.Point{
		X: w.rng.Float64()*2 - 1,
		Y: w.rng.Float64()*2 - 1,
	}
	c := w.workerColor

	for i := 0; i < job.Iterations+burnInIterations; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		af := w.affine[w.rng.Intn(len(w.affine))]
		affinePoint := af.Apply(p)
		next := applyVariations(affinePoint, w.variations)
		if !isFinite(next) || radiusSquared(next) > divergenceRadiusSquared {
			p = affine.Point{X: w.rng.Float64()*2 - 1, Y: w.rng.Float64()*2 - 1}
			c = af.Color
			continue
		}

		p = next
		c = affine.MixColor(c, af.Color)

		if i < burnInIterations {
			continue
		}

		if w.collector != nil {
			*w.collector = append(*w.collector, p)
		} else {
			render.ForEachRotationalCopy(p, w.symmetry, func(rotated affine.Point) {
				w.buf.AddPoint(rotated, c)
			})
		}
		if w.done != nil {
			w.done.Add(1)
		}
	}

	return nil
}

func buildWeightedVariations(specs []config.FunctionSpec) ([]weightedVariation, error) {
	names := make([]string, len(specs))
	for i, s := range specs {
		names[i] = s.Name
	}
	vars, err := transform.Build(names)
	if err != nil {
		return nil, err
	}

	out := make([]weightedVariation, len(vars))
	for i, v := range vars {
		out[i] = weightedVariation{variation: v, weight: specs[i].Weight}
	}
	return out, nil
}

func applyVariations(p affine.Point, vars []weightedVariation) affine.Point {
	x := 0.0
	y := 0.0
	for _, v := range vars {
		t := v.variation.Apply(p)
		x += t.X * v.weight
		y += t.Y * v.weight
	}
	return affine.Point{X: x, Y: y}
}

func splitPinnedJobs(totalIterations, workers int) []concurrency.Job {
	if workers <= 0 {
		workers = 1
	}
	jobs := make([]concurrency.Job, workers)
	base := totalIterations / workers
	rem := totalIterations % workers
	for i := 0; i < workers; i++ {
		iterations := base
		if i < rem {
			iterations++
		}
		jobs[i] = concurrency.Job{Iterations: iterations}
	}
	return jobs
}

func estimateViewport(ctx context.Context, cfg config.Config, transforms []affine.Transform, variations []weightedVariation) (render.Viewport, error) {
	sampleCount := cfg.Iterations
	if sampleCount < 10_000 {
		sampleCount = 10_000
	}
	if sampleCount > 150_000 {
		sampleCount = 150_000
	}

	workers := cfg.Threads
	jobs := splitPinnedJobs(sampleCount, workers)
	samplesByWorker := make([][]affine.Point, workers)

	err := concurrency.RunPoolPinned(ctx, jobs, func(workerID int) concurrency.Worker {
		local := make([]affine.Point, 0, jobs[workerID].Iterations)
		samplesByWorker[workerID] = local
		return &flameWorker{
			rng:         concurrency.NewWorkerRNG(int64(cfg.Seed)+workerSeedBaseOffset, workerID),
			affine:      transforms,
			variations:  variations,
			symmetry:    1,
			workerColor: transforms[workerID%len(transforms)].Color,
			collector:   &samplesByWorker[workerID],
		}
	})
	if err != nil {
		return render.Viewport{}, fmt.Errorf("estimate viewport: %w", err)
	}

	all := make([]affine.Point, 0, sampleCount)
	for _, chunk := range samplesByWorker {
		all = append(all, chunk...)
	}
	return render.ViewportFromSamples(all), nil
}

func radiusSquared(p affine.Point) float64 {
	return p.X*p.X + p.Y*p.Y
}

func isFinite(p affine.Point) bool {
	return !math.IsNaN(p.X) && !math.IsNaN(p.Y) && !math.IsInf(p.X, 0) && !math.IsInf(p.Y, 0)
}

func (r *Renderer) startProgressLogger(ctx context.Context, total int, done *atomic.Int64, periodSec int) func() {
	if r.logger == nil {
		return func() {}
	}
	if periodSec <= 0 {
		periodSec = 1
	}
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Duration(periodSec) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-ticker.C:
				d := done.Load()
				percent := float64(d) / float64(total) * 100
				r.logger.Printf("progress: %.1f%% (%d/%d)", percent, d, total)
			}
		}
	}()
	return func() {
		close(stop)
	}
}
