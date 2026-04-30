package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type Seed int64

func (s *Seed) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil
	}

	if trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("decode seed: %w", err)
		}
		value, err := ParseSeed(raw)
		if err != nil {
			return err
		}
		*s = Seed(value)
		return nil
	}

	value, err := ParseSeed(trimmed)
	if err != nil {
		return err
	}
	*s = Seed(value)
	return nil
}

type AffineSpec struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
	C float64 `json:"c"`
	D float64 `json:"d"`
	E float64 `json:"e"`
	F float64 `json:"f"`
}

type FunctionSpec struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

type BackgroundMode string

const (
	BackgroundBlack       BackgroundMode = "black"
	BackgroundTransparent BackgroundMode = "transparent"
)

type Config struct {
	Width          int            `json:"width"`
	Height         int            `json:"height"`
	Iterations     int            `json:"iteration_count"`
	OutputPath     string         `json:"output_path"`
	Threads        int            `json:"threads"`
	Seed           Seed           `json:"seed"`
	Functions      []FunctionSpec `json:"functions"`
	AffineParams   []AffineSpec   `json:"affine_params"`
	SymmetryLevel  int            `json:"symmetry_level"`
	ProgressPeriod int            `json:"progress_period"`
	LogFormat      string         `json:"log_format"`
	Background     BackgroundMode `json:"background"`
}

func ParseCLI(args []string) (Config, error) {
	configPath, help, err := parseConfigPath(args)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{}
	if help {
		cmd := newParseCommand(&cfg, &configPath)
		if err := cmd.Help(); err != nil {
			return Config{}, err
		}
		return Config{}, pflag.ErrHelp
	}

	if err := loadJSONFile(configPath, &cfg); err != nil {
		return Config{}, err
	}

	cmd := newParseCommand(&cfg, &configPath)
	if err := cmd.ParseFlags(args); err != nil {
		return Config{}, err
	}
	if err := cmd.Args(cmd, cmd.Flags().Args()); err != nil {
		return Config{}, err
	}

	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Validate(cfg Config) error {
	switch {
	case cfg.Width <= 0:
		return fmt.Errorf("width is required and must be > 0")
	case cfg.Height <= 0:
		return fmt.Errorf("height is required and must be > 0")
	case cfg.Iterations <= 0:
		return fmt.Errorf("iteration_count is required and must be > 0")
	case strings.TrimSpace(cfg.OutputPath) == "":
		return fmt.Errorf("output_path is required and must not be empty")
	case cfg.Threads <= 0:
		return fmt.Errorf("threads is required and must be > 0")
	case cfg.ProgressPeriod <= 0:
		return fmt.Errorf("progress_period is required and must be > 0")
	}

	if cfg.SymmetryLevel <= 0 {
		return fmt.Errorf("symmetry_level is required and must be >= 1")
	}

	if strings.TrimSpace(cfg.LogFormat) == "" {
		return fmt.Errorf("log_format is required (console|json)")
	}
	switch cfg.LogFormat {
	case "console", "json":
	default:
		return fmt.Errorf("log_format must be one of %q or %q, got %q", "console", "json", cfg.LogFormat)
	}

	if cfg.Background == "" {
		return fmt.Errorf("background is required (black|transparent)")
	}
	switch cfg.Background {
	case BackgroundBlack, BackgroundTransparent:
	default:
		return fmt.Errorf("background must be one of %q or %q, got %q", BackgroundBlack, BackgroundTransparent, cfg.Background)
	}

	maxThreads := runtime.NumCPU() * 4
	if cfg.Threads > maxThreads {
		return fmt.Errorf("threads must be <= %d, got %d", maxThreads, cfg.Threads)
	}

	if len(cfg.Functions) == 0 {
		return fmt.Errorf("functions is required and must contain at least one entry")
	}
	for i, fn := range cfg.Functions {
		name := strings.TrimSpace(fn.Name)
		if name == "" {
			return fmt.Errorf("functions[%d].name must not be empty", i)
		}
		if !isFinite(fn.Weight) || fn.Weight <= 0 {
			return fmt.Errorf("functions[%d].weight must be > 0, got %v", i, fn.Weight)
		}
	}

	if len(cfg.AffineParams) == 0 {
		return fmt.Errorf("affine_params is required and must contain at least one entry")
	}
	for i, spec := range cfg.AffineParams {
		if err := validateAffineSpec(i, spec); err != nil {
			return err
		}
	}

	return nil
}

func ParseSeed(raw string) (int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, fmt.Errorf("seed is empty")
	}

	if asInt, err := strconv.ParseInt(value, 10, 64); err == nil {
		return asInt, nil
	}

	asFloat, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid seed %q", raw)
	}
	if !isFinite(asFloat) {
		return 0, fmt.Errorf("seed must be finite, got %q", raw)
	}
	return int64(math.Float64bits(asFloat)), nil
}

func parseConfigPath(args []string) (string, bool, error) {
	var configPath string
	var help bool

	cmd := &cobra.Command{
		Use:           "flame",
		SilenceErrors: true,
		SilenceUsage:  true,
		FParseErrWhitelist: cobra.FParseErrWhitelist{
			UnknownFlags: true,
		},
	}
	cmd.Flags().StringVar(&configPath, "config", "", "json config path")
	cmd.Flags().BoolVarP(&help, "help", "h", false, "help for flame")

	if err := cmd.ParseFlags(args); err != nil {
		return "", false, err
	}
	return configPath, help, nil
}

func newParseCommand(cfg *Config, configPath *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "flame",
		Short: "Generate fractal flame images (chaos game) and save as PNG",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	fs := cmd.Flags()
	fs.StringVar(&cfg.LogFormat, "log-format", cfg.LogFormat, "log format: console|json")
	fs.IntVarP(&cfg.Width, "width", "w", cfg.Width, "image width")
	fs.IntVar(&cfg.Height, "height", cfg.Height, "image height")
	fs.IntVarP(&cfg.Iterations, "iteration-count", "i", cfg.Iterations, "iteration count")
	fs.StringVarP(&cfg.OutputPath, "output-path", "o", cfg.OutputPath, "output png path")
	fs.IntVarP(&cfg.Threads, "threads", "t", cfg.Threads, "worker count")
	fs.Var(&seedFlag{target: &cfg.Seed}, "seed", "seed (int or float)")
	fs.IntVarP(&cfg.ProgressPeriod, "progress-period", "p", cfg.ProgressPeriod, "progress log period in seconds")
	fs.IntVarP(&cfg.SymmetryLevel, "symmetry-level", "s", cfg.SymmetryLevel, "rotational symmetry level")
	fs.StringVar(configPath, "config", *configPath, "json config path")
	fs.StringVar((*string)(&cfg.Background), "background", string(cfg.Background), "background mode: black|transparent")
	fs.Var(&functionFlag{target: &cfg.Functions}, "function", "function spec, repeatable: --function name=weight")
	fs.Var(&affineFlag{target: &cfg.AffineParams}, "affine", "affine spec, repeatable: --affine a,b,c,d,e,f")

	cmd.InitDefaultHelpFlag()
	return cmd
}

func loadJSONFile(path string, cfg *Config) (retErr error) {
	if path == "" {
		return nil
	}
	if cfg == nil {
		return fmt.Errorf("config must not be nil")
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open config %q: %w", path, err)
	}
	defer func() {
		if err := f.Close(); err != nil && retErr == nil {
			retErr = fmt.Errorf("close config %q: %w", path, err)
		}
	}()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(cfg); err != nil {
		return fmt.Errorf("decode config %q: %w", path, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("decode config %q: trailing data after top-level object", path)
	}
	return nil
}

func parseFunctionSpec(raw string) (FunctionSpec, error) {
	value := strings.TrimSpace(raw)
	name, weightText, ok := strings.Cut(value, "=")
	if !ok {
		return FunctionSpec{}, fmt.Errorf("invalid function %q, expected name=weight", raw)
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return FunctionSpec{}, fmt.Errorf("function name must not be empty in %q", raw)
	}

	weight, err := strconv.ParseFloat(strings.TrimSpace(weightText), 64)
	if err != nil {
		return FunctionSpec{}, fmt.Errorf("invalid function weight in %q", raw)
	}
	if !isFinite(weight) || weight <= 0 {
		return FunctionSpec{}, fmt.Errorf("function weight must be > 0 in %q", raw)
	}

	return FunctionSpec{Name: name, Weight: weight}, nil
}

func parseAffineSpec(raw string) (AffineSpec, error) {
	parts := strings.Split(strings.TrimSpace(raw), ",")
	if len(parts) != 6 {
		return AffineSpec{}, fmt.Errorf("invalid affine %q, expected a,b,c,d,e,f", raw)
	}

	values := make([]float64, 6)
	for i, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return AffineSpec{}, fmt.Errorf("invalid affine value %q", part)
		}
		if !isFinite(value) {
			return AffineSpec{}, fmt.Errorf("affine value must be finite in %q", raw)
		}
		values[i] = value
	}

	return AffineSpec{
		A: values[0],
		B: values[1],
		C: values[2],
		D: values[3],
		E: values[4],
		F: values[5],
	}, nil
}

func validateAffineSpec(index int, spec AffineSpec) error {
	fields := []struct {
		name  string
		value float64
	}{
		{name: "a", value: spec.A},
		{name: "b", value: spec.B},
		{name: "c", value: spec.C},
		{name: "d", value: spec.D},
		{name: "e", value: spec.E},
		{name: "f", value: spec.F},
	}

	for _, field := range fields {
		if !isFinite(field.value) {
			return fmt.Errorf("affine_params[%d].%s must be finite", index, field.name)
		}
	}
	return nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

type seedFlag struct {
	target *Seed
}

func (v *seedFlag) String() string {
	if v == nil || v.target == nil {
		return ""
	}
	return strconv.FormatInt(int64(*v.target), 10)
}

func (v *seedFlag) Set(raw string) error {
	value, err := ParseSeed(raw)
	if err != nil {
		return fmt.Errorf("parse --seed: %w", err)
	}
	*v.target = Seed(value)
	return nil
}

func (v *seedFlag) Type() string {
	return "seed"
}

type functionFlag struct {
	target  *[]FunctionSpec
	changed bool
}

func (v *functionFlag) String() string {
	if v == nil || v.target == nil || len(*v.target) == 0 {
		return ""
	}

	parts := make([]string, len(*v.target))
	for i, spec := range *v.target {
		parts[i] = fmt.Sprintf("%s=%g", spec.Name, spec.Weight)
	}
	return strings.Join(parts, ",")
}

func (v *functionFlag) Set(raw string) error {
	spec, err := parseFunctionSpec(raw)
	if err != nil {
		return fmt.Errorf("parse --function: %w", err)
	}
	if !v.changed {
		*v.target = (*v.target)[:0]
		v.changed = true
	}
	*v.target = append(*v.target, spec)
	return nil
}

func (v *functionFlag) Type() string {
	return "function"
}

type affineFlag struct {
	target  *[]AffineSpec
	changed bool
}

func (v *affineFlag) String() string {
	if v == nil || v.target == nil || len(*v.target) == 0 {
		return ""
	}

	parts := make([]string, len(*v.target))
	for i, spec := range *v.target {
		parts[i] = fmt.Sprintf("%g,%g,%g,%g,%g,%g", spec.A, spec.B, spec.C, spec.D, spec.E, spec.F)
	}
	return strings.Join(parts, ";")
}

func (v *affineFlag) Set(raw string) error {
	spec, err := parseAffineSpec(raw)
	if err != nil {
		return fmt.Errorf("parse --affine: %w", err)
	}
	if !v.changed {
		*v.target = (*v.target)[:0]
		v.changed = true
	}
	*v.target = append(*v.target, spec)
	return nil
}

func (v *affineFlag) Type() string {
	return "affine"
}
