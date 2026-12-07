package config

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"dicomviewer/internal/domain/presets"
)

type SyncSettings struct{ Width, Center, Preset, LUT, Invert, Zoom, Position, Navigation bool }
type DisplaySettings struct {
	GroupPatients  bool
	Version        int
	Advanced       bool
	LevelDirection int
	Sync           SyncSettings
	Shortcuts      map[string]string
}

func DefaultDisplay() DisplaySettings {
	return DisplaySettings{Version: 1, LevelDirection: 1, Shortcuts: map[string]string{"Invert": "I", "Restore": "R", "Window": "W", "Auto": "A"}}
}
func (d DisplaySettings) Valid() bool {
	if d.Version != 1 || (d.LevelDirection != 1 && d.LevelDirection != -1) || len(d.Shortcuts) > 4 {
		return false
	}
	seen := map[string]bool{}
	for action, key := range d.Shortcuts {
		if action != "Invert" && action != "Restore" && action != "Window" && action != "Auto" {
			return false
		}
		// Avoid collision with navigation/layout/open/tool shortcuts.
		if key == "" {
			continue
		}
		if len(key) != 1 || !strings.Contains("ABCDEGHIJKLNQRSTUVWXY", key) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}
func readJSON(path string, limit int, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit+1)))
	if err != nil {
		return err
	}
	if len(data) > limit || json.Unmarshal(data, v) != nil {
		return errors.New("Configuración JSON inválida o excesiva")
	}
	return nil
}
func (s *Store) loadDisplay() error {
	var failures []error
	if err := s.loadPatientAliases(); err != nil {
		failures = append(failures, err)
	}
	value := DefaultDisplay()
	value.Version = 0 // An existing file must identify its schema explicitly.
	if err := readJSON(filepath.Join(s.dir, "display.json"), 8192, &value); err != nil && !os.IsNotExist(err) {
		failures = append(failures, errors.New("display.json inválido: se usan preferencias iniciales"))
	} else if err == nil {
		if value.Valid() {
			s.Display = value
		} else {
			failures = append(failures, errors.New("display.json contiene preferencias inválidas"))
		}
	}
	f, err := os.Open(filepath.Join(s.dir, "presets.json"))
	if err == nil {
		file, err := presets.Read(f)
		f.Close()
		if err != nil {
			failures = append(failures, err)
		} else {
			s.Catalog.Presets = file
		}
	} else if !os.IsNotExist(err) {
		failures = append(failures, errors.New("presets.json inaccesible"))
	}
	if err := loadPalettes(s.Catalog, filepath.Join(s.dir, "luts")); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}
func (s *Store) saveDisplayFile(name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return s.saveFile(name, data)
}

// saveFile publishes already encoded private configuration through one atomic path.
func (s *Store) saveFile(name string, data []byte) error {
	var err error
	if s.dir == "" || os.MkdirAll(s.dir, 0700) != nil {
		return s.saveTemporary(name, data)
	}
	f, err := os.CreateTemp(s.dir, ".display-*")
	if err != nil {
		return s.saveTemporary(name, data)
	}
	path := f.Name()
	defer os.Remove(path)
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return s.saveTemporary(name, data)
	}
	if err = os.Rename(path, filepath.Join(s.dir, name)); err != nil {
		return s.saveTemporary(name, data)
	}
	return nil
}

// SaveDisplay writes an immutable UI snapshot, never study presentation state.
func (s *Store) SaveDisplay(value DisplaySettings) error {
	if !value.Valid() {
		return errors.New("Preferencias de visualización inválidas")
	}
	return s.saveDisplayFile("display.json", value)
}
func (s *Store) SavePresets(value presets.File) error {
	if err := presets.Validate(value); err != nil {
		return err
	}
	return s.saveDisplayFile("presets.json", value)
}
