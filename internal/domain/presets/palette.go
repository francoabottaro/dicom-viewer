package presets

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"

	"dicomviewer/internal/domain/imaging"
)

func ReadPalette(name string, r io.Reader) (*imaging.Palette, error) {
	if !validName(name) {
		return nil, errors.New("Nombre LUT inválido")
	}
	data, err := io.ReadAll(io.LimitReader(r, 8193))
	if err != nil {
		return nil, err
	}
	if len(data) > 8192 {
		return nil, errors.New("LUT excede8KiB")
	}
	p := &imaging.Palette{Name: name}
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 128), 128)
	n := 0
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if n >= 256 || len(fields) != 3 {
			return nil, errors.New("LUT requiere256 filas de tres componentes RGB")
		}
		var components [3]uint8
		for j, field := range fields {
			v, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				return nil, errors.New("Componente RGB fuera de0–255")
			}
			components[j] = uint8(v)
		}
		p.Values[n] = imaging.RGB{R: components[0], G: components[1], B: components[2]}
		n++
	}
	if s.Err() != nil || n != 256 {
		return nil, errors.New("LUT requiere exactamente256 filas RGB válidas")
	}
	p.Prepare()
	return p, nil
}
func (c *Catalog) Palette(name string) (*imaging.Palette, error) {
	if name == "" || name == "Default" || name == "Gray" {
		return nil, nil
	}
	for _, p := range c.Palettes {
		if p.Name == name {
			return p, nil
		}
	}
	return nil, errors.New("LUT seleccionada no está disponible")
}
