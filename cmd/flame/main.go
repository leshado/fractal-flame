package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"fractal-flame/internal/config"
	"fractal-flame/internal/engine"
	imageio "fractal-flame/internal/image"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/pflag"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, err := config.ParseCLI(args)
	if err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("config error: %w", err)
	}

	logger := newLogger(os.Stdout, cfg.LogFormat)

	renderer := engine.NewRenderer(engineLogger{z: logger})
	result, stats, err := renderer.Render(ctx, cfg)
	if err != nil {
		return fmt.Errorf("render error: %w", err)
	}

	if err = imageio.WritePNG(cfg.OutputPath, result); err != nil {
		return fmt.Errorf("image write error: %w", err)
	}

	logger.Info().
		Str("output", cfg.OutputPath).
		Dur("duration", stats.Duration).
		Uint64("points", stats.PointsPlotted).
		Int("threads", cfg.Threads).
		Msg("done")
	return nil
}

func newLogger(w io.Writer, format string) zerolog.Logger {
	var out = w
	if format == "console" {
		out = zerolog.ConsoleWriter{Out: w, TimeFormat: time.RFC3339}
	}
	logger := zerolog.New(out).With().Timestamp().Logger()
	log.Logger = logger
	return logger
}

type engineLogger struct {
	z zerolog.Logger
}

func (l engineLogger) Printf(format string, args ...any) {
	l.z.Info().Msgf(format, args...)
}
