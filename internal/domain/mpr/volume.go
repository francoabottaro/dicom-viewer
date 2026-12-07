package mpr

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

const DefaultMaxBytes int64 = 256 << 20

func VolumeLimit(n int64) int64 {
	if n <= 0 || n > DefaultMaxBytes {
		return DefaultMaxBytes
	}
	return n
}

type Source struct {
	Info    dicom.Info
	Version string
	Decode  func(context.Context) (*imaging.Image, error)
}
type Progress func(done, total int, action string)
type Volume struct {
	statsMu   sync.Mutex
	stats     imaging.Statistics
	Geometry  Geometry
	Base      dicom.Info
	Format    imaging.Format
	Default   imaging.Window
	SeriesUID [3]string
	UIDs      [3][]string
	Data      []byte `json:"-"`
}

// Statistics uses the original volume samples once, not the current reformat.
func (v *Volume) Statistics(ctx context.Context) (imaging.Statistics, error) {
	v.statsMu.Lock()
	defer v.statsMu.Unlock()
	if v.stats.Ready {
		return v.stats, ctx.Err()
	}
	img := &imaging.Image{Format: v.Format, Data: v.Data}
	s, err := img.Statistics(ctx)
	if err == nil {
		v.stats = s
	}
	return s, err
}

func Build(ctx context.Context, sources []Source, limit int64, progress Progress, random func([]byte) (int, error)) (*Volume, error) {
	return build(ctx, sources, limit, progress, random, false)
}

// BuildApproximate accepts irregular slice positions for a transient preview.
// The remaining geometric, sample and size requirements still apply.
func BuildApproximate(ctx context.Context, sources []Source, limit int64, progress Progress, random func([]byte) (int, error)) (*Volume, error) {
	return build(ctx, sources, limit, progress, random, true)
}

func build(ctx context.Context, sources []Source, limit int64, progress Progress, random func([]byte) (int, error), allowIrregular bool) (*Volume, error) {
	infos := make([]dicom.Info, len(sources))
	for i, s := range sources {
		infos[i] = s.Info
	}
	g, err := validate(infos, limit, allowIrregular)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	bytes := infos[0].Format.Allocated / 8
	size := int64(bytes)
	for _, n := range g.Dimensions {
		size *= int64(n)
	}
	v := &Volume{Geometry: g, Base: infos[g.Order[0]], Data: make([]byte, int(size))}
	strides := voxelStrides(g.Dimensions, bytes)
	var inputSteps [3]int
	origin := 0
	for axis, patientAxis := range g.InputAxes {
		inputSteps[axis] = strides[patientAxis] * g.InputSigns[axis]
		if inputSteps[axis] < 0 {
			origin += (g.Dimensions[patientAxis] - 1) * strides[patientAxis]
		}
	}
	for slice, index := range g.Order {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if sources[index].Decode == nil {
			return nil, errors.New("MPR: falta lector del corte")
		}
		img, e := sources[index].Decode(ctx)
		if e != nil {
			return nil, fmt.Errorf("MPR: error al leer corte %d: %w", slice+1, e)
		}
		if img == nil {
			return nil, errors.New("MPR: lector devolvió una imagen vacía")
		}
		if slice == 0 {
			v.Format = img.Format
			v.Default = img.Default
		} else if !compatible(v.Format, img.Format) {
			return nil, errors.New("MPR: las transformaciones de intensidad/LUT varían entre cortes")
		}
		if !CompatibleWithoutLUT(infos[index].Format, img.Format) || len(img.Data) != img.Width*img.Height*bytes {
			return nil, errors.New("MPR: el original cambió o sus píxeles no coinciden con la geometría")
		}
		rowBytes := img.Width * bytes
		target := origin + slice*inputSteps[2]
		for row := 0; row < img.Height; row++ {
			if row%16 == 0 {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
			}
			line := img.Data[row*rowBytes : (row+1)*rowBytes]
			if inputSteps[0] == bytes {
				copy(v.Data[target:target+rowBytes], line)
			} else {
				for src, dst := 0, target; src < rowBytes; src, dst = src+bytes, dst+inputSteps[0] {
					copy(v.Data[dst:dst+bytes], line[src:src+bytes])
				}
			}
			target += inputSteps[1]
		}
		if progress != nil {
			progress(slice+1, len(sources), "Leyendo volumen")
		}
	}
	if err := v.assignUIDs(random); err != nil {
		return nil, err
	}
	return v, nil
}
func CompatibleWithoutLUT(a, b imaging.Format) bool {
	a.Modality, a.VOI, a.Presentation = nil, nil, nil
	b.Modality, b.VOI, b.Presentation = nil, nil, nil
	a.VOIs, b.VOIs = nil, nil
	return reflect.DeepEqual(a, b)
}

// The canonical volume stores LPS X samples contiguously, followed by Y and Z.
func voxelStrides(dimensions [3]int, bytes int) [3]int {
	return [3]int{bytes, dimensions[0] * bytes, dimensions[0] * dimensions[1] * bytes}
}

func (v *Volume) Slice(ctx context.Context, p Plane, index int) (dicom.Info, *imaging.Image, error) {
	return v.SliceWithBuffer(ctx, p, index, nil)
}

// The cache writer owns its scratch buffer and writes each slice synchronously.
// Slice passes nil so decoded images retained by the viewport have their own pixels.
func (v *Volume) SliceWithBuffer(ctx context.Context, p Plane, index int, pixels []byte) (dicom.Info, *imaging.Image, error) {
	if p < Axial || p > Sagittal {
		return dicom.Info{}, nil, errors.New("MPR: plano inválido")
	}
	g := v.Geometry
	c, r, z, sign := p.Axes()
	if index < 0 || index >= g.Dimensions[z] {
		return dicom.Info{}, nil, errors.New("MPR: corte fuera de rango")
	}
	if err := ctx.Err(); err != nil {
		return dicom.Info{}, nil, err
	}
	f := v.Format
	f.Width, f.Height = g.Dimensions[c], g.Dimensions[r]
	f.ColSpacing, f.RowSpacing = g.Spacing[c], g.Spacing[r]
	f.Unit = v.Format.Unit
	bytes := f.Allocated / 8
	rowBytes := f.Width * bytes
	size := rowBytes * f.Height
	if cap(pixels) >= size {
		pixels = pixels[:size]
	} else {
		pixels = make([]byte, size)
	}
	img := &imaging.Image{Format: f, Default: v.Default, Data: pixels}
	strides := voxelStrides(g.Dimensions, bytes)
	source := index * strides[z]
	if sign < 0 {
		source += (f.Height - 1) * strides[r]
	}
	for y := 0; y < f.Height; y++ {
		if y%16 == 0 {
			if e := ctx.Err(); e != nil {
				return dicom.Info{}, nil, e
			}
		}
		line := img.Data[y*rowBytes : (y+1)*rowBytes]
		if strides[c] == bytes {
			copy(line, v.Data[source:source+rowBytes])
		} else {
			for dst, src := 0, source; dst < rowBytes; dst, src = dst+bytes, src+strides[c] {
				copy(line[dst:dst+bytes], v.Data[src:src+bytes])
			}
		}
		source += sign * strides[r]
	}
	info := v.Base
	info.Format = f
	info.Series = v.SeriesUID[p]
	info.UID = v.UIDs[p][index]
	info.Class = "1.2.840.10008.5.1.4.1.1.7"
	info.Syntax = "1.2.840.10008.1.2.1"
	info.SeriesNumber = 1000 + int(p)
	info.SeriesText = strconv.Itoa(info.SeriesNumber)
	info.Instance = index + 1
	info.InstanceText = strconv.Itoa(index + 1)
	info.Frames = 1
	info.Opaque = false
	info.ImageType = "DERIVED\\SECONDARY\\MPR"
	name := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v.Base.Description), "[MPR]"))
	for len(name) > 58 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	info.Description = strings.TrimSpace(name) + " [MPR]"
	info.Thickness = ds(g.Spacing[z])
	if p == g.SourcePlane {
		info.Thickness = v.Base.Thickness
	}
	info.SliceSpacing = ds(g.Spacing[z])
	info.Laterality = g.Laterality
	info.PixelSpacing = ds(f.RowSpacing) + "\\" + ds(f.ColSpacing)
	info.GantryTilt = "0"
	var col, row [3]float64
	col[c] = 1
	row[r] = float64(sign)
	info.ImageOrientation = vector(col) + "\\" + vector(row)
	info.Orientation = info.ImageOrientation
	var xyz [3]int
	xyz[z] = index
	if sign < 0 {
		xyz[r] = g.Dimensions[r] - 1
	}
	pos := g.Physical(xyz)
	info.ImagePosition = vector(pos)
	info.Location = ds(pos[z])
	info.Offset = 0
	info.Bytes = len(img.Data)
	info.Size = 0
	info.References = nil
	return info, img, nil
}
func ds(x float64) string        { return strconv.FormatFloat(x, 'g', 9, 64) }
func vector(v [3]float64) string { return ds(v[0]) + "\\" + ds(v[1]) + "\\" + ds(v[2]) }
