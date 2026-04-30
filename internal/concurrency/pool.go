package concurrency

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

type Job struct {
	Iterations int
}

type Worker interface {
	Process(ctx context.Context, job Job) error
}

func RunPoolPinned(ctx context.Context, jobs []Job, factory func(workerID int) Worker) error {
	if ctx == nil {
		return fmt.Errorf("context must not be nil")
	}
	workerCount := len(jobs)
	if workerCount <= 0 {
		return nil
	}

	g, gctx := errgroup.WithContext(ctx)
	for i := 0; i < workerCount; i++ {
		worker := factory(i)
		job := jobs[i]
		g.Go(func() error {
			return worker.Process(gctx, job)
		})
	}
	return g.Wait()
}
