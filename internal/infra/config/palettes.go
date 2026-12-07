package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"dicomviewer/internal/domain/presets"
)

func loadPalettes(c *presets.Catalog, dir string) error {
	folder, err := os.Open(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return errors.New("No se puede leer config/luts")
	}
	defer folder.Close()
	entries, err := folder.ReadDir(65)
	if err != nil && err != io.EOF {
		return errors.New("No se puede enumerar config/luts")
	}
	if len(entries) > 64 {
		return errors.New("config/luts contiene demasiadas entradas")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	seen := map[string]bool{"default": true}
	key := func(s string) string { return strings.ToLower(norm.NFC.String(s)) }
	for _, p := range c.Palettes {
		seen[key(p.Name)] = true
	}
	var failures []error
	count := 0
	for _, entry := range entries {
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".lut" && ext != ".txt" {
			continue
		}
		count++
		if count > 32 {
			failures = append(failures, errors.New("Máximo32 tablas adicionales"))
			break
		}
		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		st, err := entry.Info()
		if err != nil || !entry.Type().IsRegular() || st.Size() > 8192 || seen[key(name)] {
			failures = append(failures, fmt.Errorf("LUT %q rechazada: tipo, tamaño o nombre duplicado", name))
			continue
		}
		f, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			failures = append(failures, errors.New("LUT adicional inaccesible"))
			continue
		}
		p, err := presets.ReadPalette(name, f)
		f.Close()
		if err != nil {
			failures = append(failures, fmt.Errorf("LUT %q: %w", name, err))
			continue
		}
		seen[key(name)] = true
		c.Palettes = append(c.Palettes, p)
	}
	return errors.Join(failures...)
}
