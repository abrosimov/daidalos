package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

func seconds(d time.Duration) float64 {
	return math.Round(d.Seconds()*10) / 10
}

// stableJSON lays a value out as every file this repository's programs write
// is laid out: two-space indent, map keys sorted, one final newline.
func stableJSON(v any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func writeJSON(dir, name string, v any) error {
	data, err := stableJSON(v)
	if err != nil {
		return fmt.Errorf("laying out %s: %w", name, err)
	}
	return writeFile(dir, name, data)
}

func writeFile(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating the results directory %s: %w", dir, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
