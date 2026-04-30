package image

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

func WritePNG(path string, img image.Image) error {
	if img == nil {
		return fmt.Errorf("image is nil")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory %q: %w", dir, err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file %q: %w", path, err)
	}
	var retErr error
	defer func() {
		if cerr := f.Close(); cerr != nil && retErr == nil {
			retErr = fmt.Errorf("close output file %q: %w", path, cerr)
		}
	}()

	if err = png.Encode(f, img); err != nil {
		retErr = fmt.Errorf("encode png %q: %w", path, err)
		return retErr
	}
	return retErr
}
