// Package mpr reconstructs axis-aligned orthogonal planes in patient LPS space.
// Geometry follows DICOM PS3.3 C.7.6.2, independently of Fyne.
package mpr

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

type Plane int

const (
	Axial Plane = iota
	Coronal
	Sagittal
)

func (p Plane) String() string {
	switch p {
	case Axial:
		return "AXIAL"
	case Coronal:
		return "CORONAL"
	case Sagittal:
		return "SAGITAL"
	}
	return "—"
}

// Axes returns column, row and slice axes, and the row direction in LPS.
func (p Plane) Axes() (col, row, slice, sign int) {
	switch p {
	case Coronal:
		return 0, 2, 1, -1
	case Sagittal:
		return 1, 2, 0, -1
	default:
		return 0, 1, 2, 1
	}
}

type Geometry struct {
	Dimensions            [3]int
	Spacing, Origin       [3]float64
	InputAxes, InputSigns [3]int
	Order                 []int
	SourcePlane           Plane
	Laterality            string
	Warnings              []string
	Approximate           bool `json:"-"`
}

// IrregularSpacingError allows the caller to offer an explicit in-memory preview.
type IrregularSpacingError struct {
	Deviation, Tolerance float64
}

func (e *IrregularSpacingError) Error() string {
	return fmt.Sprintf("MPR: espaciado de cortes irregular (desviación %.4g mm, tolerancia %.4g mm). Puede revisar la serie en el visor 2D", e.Deviation, e.Tolerance)
}

func ParseCoordinates(s string, n int) ([]float64, error) {
	parts := strings.Split(s, "\\")
	if len(parts) != n {
		return nil, errors.New("MPR: faltan geometría o espaciado DICOM")
	}
	out := make([]float64, n)
	for i, s := range parts {
		x, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("MPR: geometría DICOM inválida")
		}
		out[i] = x
	}
	return out, nil
}
func cardinal(v []float64) (int, int, error) {
	axis := -1
	sign := 1
	for i, x := range v {
		if math.Abs(math.Abs(x)-1) < 1e-4 {
			if axis != -1 {
				return 0, 0, errors.New("MPR: orientación no ortogonal")
			}
			axis = i
			if x < 0 {
				sign = -1
			}
		} else if math.Abs(x) > 1e-4 {
			return 0, 0, errors.New("MPR: pila oblicua o gantry tilt; sólo se admite MPR ortogonal alineado")
		}
	}
	if axis < 0 {
		return 0, 0, errors.New("MPR: orientación no válida")
	}
	return axis, sign, nil
}
func compatible(a, b imaging.Format) bool {
	if len(a.Windows) != len(b.Windows) || len(a.VOIs) != len(b.VOIs) {
		return false
	}
	for n, w := range a.Windows {
		if w.Window != b.Windows[n].Window || w.Function != b.Windows[n].Function {
			return false
		}
	}
	for n, v := range a.VOIs {
		if !reflect.DeepEqual(v.LUT, b.VOIs[n].LUT) {
			return false
		}
	}
	return a.Width == b.Width && a.Height == b.Height && a.Allocated == b.Allocated && a.Stored == b.Stored && a.High == b.High && a.Signed == b.Signed && a.Negative == b.Negative && a.Slope == b.Slope && a.Intercept == b.Intercept && a.Window == b.Window && a.Function == b.Function && a.Padding == b.Padding && a.PadMin == b.PadMin && a.PadMax == b.PadMax && reflect.DeepEqual(a.Modality, b.Modality) && reflect.DeepEqual(a.VOI, b.VOI) && reflect.DeepEqual(a.Presentation, b.Presentation)
}
func Validate(infos []dicom.Info, maxBytes int64) (Geometry, error) {
	return validate(infos, maxBytes, false)
}

func validate(infos []dicom.Info, maxBytes int64, allowIrregular bool) (Geometry, error) {
	maxBytes = VolumeLimit(maxBytes)
	var g Geometry
	if len(infos) < 2 {
		return g, errors.New("MPR: se necesitan al menos dos cortes de la misma serie")
	}
	if len(infos) > 8192 {
		return g, errors.New("MPR: la serie supera el límite de 8192 cortes")
	}
	first := infos[0]
	if first.FrameOfReference == "" {
		return g, errors.New("MPR: falta FrameOfReferenceUID")
	}
	for _, uid := range []string{first.Study, first.Series, first.FrameOfReference} {
		if len(uid) > 64 || !ValidUID(uid) {
			return g, errors.New("MPR: identificadores geométricos DICOM inválidos")
		}
	}
	iop, err := ParseCoordinates(first.ImageOrientation, 6)
	if err != nil {
		return g, err
	}
	spacing, err := ParseCoordinates(first.PixelSpacing, 2)
	if err != nil {
		return g, err
	}
	if spacing[0] <= 0 || spacing[1] <= 0 {
		return g, errors.New("MPR: PixelSpacing debe ser positivo")
	}
	if !strings.HasPrefix(first.Format.Unit, "mm") || math.Abs(first.Format.RowSpacing-spacing[0]) > 1e-6 || math.Abs(first.Format.ColSpacing-spacing[1]) > 1e-6 {
		return g, errors.New("MPR: PixelSpacing no coincide con la geometría de píxeles")
	}
	c, cs, err := cardinal(iop[:3])
	if err != nil {
		return g, err
	}
	r, rs, err := cardinal(iop[3:])
	if err != nil {
		return g, err
	}
	if c == r {
		return g, errors.New("MPR: cosenos de dirección no ortogonales")
	}
	normal := []float64{iop[1]*iop[5] - iop[2]*iop[4], iop[2]*iop[3] - iop[0]*iop[5], iop[0]*iop[4] - iop[1]*iop[3]}
	z, zs, err := cardinal(normal)
	if err != nil {
		return g, err
	}
	g.InputAxes = [3]int{c, r, z}
	g.InputSigns = [3]int{cs, rs, zs}
	g.Dimensions[c] = first.Format.Width
	g.Dimensions[r] = first.Format.Height
	g.Dimensions[z] = len(infos)
	g.Spacing[c] = spacing[1]
	g.Spacing[r] = spacing[0]
	switch z {
	case 0:
		g.SourcePlane = Sagittal
	case 1:
		g.SourcePlane = Coronal
	case 2:
		g.SourcePlane = Axial
	}
	if math.Abs(spacing[0]-spacing[1]) > 1e-6 {
		g.Warnings = append(g.Warnings, "Píxel no cuadrado: se conserva el aspecto físico de PixelSpacing")
	}
	positions := make([][]float64, len(infos))
	seen := map[string]bool{}
	if first.Laterality == "L" || first.Laterality == "R" {
		g.Laterality = first.Laterality
	}
	for i, info := range infos {
		if info.Opaque || info.Frames > 1 || info.Study != first.Study || info.Series != first.Series || info.Class != first.Class || info.Modality != first.Modality || info.FrameOfReference != first.FrameOfReference || info.PatientID != first.PatientID || info.Issuer != first.Issuer || info.Patient != first.Patient || info.RescaleType != first.RescaleType || info.ModalityUnits != first.ModalityUnits || !compatible(first.Format, info.Format) {
			return g, errors.New("MPR: pila heterogénea, multiframe o formato no compatible")
		}
		if len(info.UID) > 64 || !ValidUID(info.UID) || seen[info.UID] {
			return g, errors.New("MPR: instancias duplicadas o sin UID")
		}
		seen[info.UID] = true
		if info.Laterality != g.Laterality {
			g.Laterality = ""
		}
		if info.GantryTilt != "" {
			tilt, e := strconv.ParseFloat(info.GantryTilt, 64)
			if e != nil || math.IsNaN(tilt) || math.IsInf(tilt, 0) || math.Abs(tilt) > 1e-4 {
				return g, errors.New("MPR: gantry tilt no admitido para reconstrucción ortogonal")
			}
		}
		v, e := ParseCoordinates(info.ImageOrientation, 6)
		if e != nil {
			return g, e
		}
		for j, x := range v {
			if math.Abs(x-iop[j]) > 1e-4 {
				return g, errors.New("MPR: orientación variable entre cortes")
			}
		}
		s, e := ParseCoordinates(info.PixelSpacing, 2)
		if e != nil {
			return g, e
		}
		if math.Abs(s[0]-spacing[0]) > 1e-6 || math.Abs(s[1]-spacing[1]) > 1e-6 {
			return g, errors.New("MPR: PixelSpacing variable entre cortes")
		}
		positions[i], e = ParseCoordinates(info.ImagePosition, 3)
		if e != nil {
			return g, e
		}
		g.Order = append(g.Order, i)
	}
	sort.Slice(g.Order, func(a, b int) bool {
		return positions[g.Order[a]][z]*float64(zs) < positions[g.Order[b]][z]*float64(zs)
	})
	p0 := positions[g.Order[0]]
	last := positions[g.Order[len(g.Order)-1]]
	sign := float64(zs)
	// Use the full measured span so rounding in one interval cannot accumulate.
	gap := (last[z] - p0[z]) * sign / float64(len(g.Order)-1)
	if math.IsInf(gap, 0) {
		return g, errors.New("MPR: dimensiones físicas fuera de rango")
	}
	tolerance := math.Max(.01, gap*.01)
	var maxDeviation float64
	previous := p0[z]
	for n, index := range g.Order[1:] {
		p := positions[index]
		interval := (p[z] - previous) * sign
		if interval <= 1e-4 {
			return g, errors.New("MPR: cortes duplicados o separación ausente")
		}
		previous = p[z]
		distance := (p[z] - p0[z]) * sign
		maxDeviation = max(maxDeviation, math.Abs(interval-gap), math.Abs(distance-float64(n+1)*gap))
		if math.Abs(p[c]-p0[c]) > .01 || math.Abs(p[r]-p0[r]) > .01 {
			return g, errors.New("MPR: desplazamiento lateral entre cortes (gantry tilt)")
		}
	}
	g.Spacing[z] = gap
	for i, x := range p0 {
		g.Origin[i] = x
	}
	for axis, input := range g.InputAxes {
		if g.InputSigns[axis] < 0 {
			g.Origin[input] -= float64(g.Dimensions[input]-1) * g.Spacing[input]
		}
	}
	bytes := int64(first.Format.Allocated / 8)
	if bytes != 1 && bytes != 2 {
		return g, errors.New("MPR: sólo muestras nativas de 8/16 bits")
	}
	for _, n := range g.Dimensions {
		if n < 1 || n > 8192 || bytes > maxBytes/int64(n) {
			return g, fmt.Errorf("MPR: volumen fuera del presupuesto de %d MiB", maxBytes>>20)
		}
		bytes *= int64(n)
	}
	for axis, n := range g.Dimensions {
		if math.IsInf(g.Origin[axis]+float64(n)*g.Spacing[axis], 0) {
			return g, errors.New("MPR: dimensiones físicas fuera de rango")
		}
	}
	for p := Axial; p <= Sagittal; p++ {
		c, r, _, _ := p.Axes()
		if int64(g.Dimensions[c])*int64(g.Dimensions[r])*int64(first.Format.Allocated/8) > dicom.MaxPixelBytes {
			return g, errors.New("MPR: un plano derivado excede el límite de imagen de 32 MiB")
		}
	}
	if maxDeviation > tolerance+1e-9 {
		if !allowIrregular {
			return g, &IrregularSpacingError{Deviation: maxDeviation, Tolerance: tolerance}
		}
		// Keep the measured endpoints and place the existing samples on the
		// average grid. No additional slices or voxel values are synthesized.
		g.Approximate = true
	}
	return g, nil
}

func (g Geometry) CenterOf(info dicom.Info) ([3]int, error) {
	pos, e := ParseCoordinates(info.ImagePosition, 3)
	if e != nil {
		return [3]int{}, e
	}
	cos, e := ParseCoordinates(info.ImageOrientation, 6)
	if e != nil {
		return [3]int{}, e
	}
	sp, e := ParseCoordinates(info.PixelSpacing, 2)
	if e != nil {
		return [3]int{}, e
	}
	var out [3]int
	for axis := 0; axis < 3; axis++ {
		x := pos[axis] + cos[axis]*float64(info.Format.Width-1)*sp[1]/2 + cos[axis+3]*float64(info.Format.Height-1)*sp[0]/2
		out[axis] = max(0, min(g.Dimensions[axis]-1, int(math.Round((x-g.Origin[axis])/g.Spacing[axis]))))
	}
	return out, nil
}
func (g Geometry) Physical(voxel [3]int) [3]float64 {
	var p [3]float64
	for i, n := range voxel {
		p[i] = g.Origin[i] + float64(n)*g.Spacing[i]
	}
	return p
}
func (g Geometry) Crosshair(p Plane, voxel [3]int) (x, y int) {
	c, r, _, sign := p.Axes()
	x, y = voxel[c], voxel[r]
	if sign < 0 {
		y = g.Dimensions[r] - 1 - y
	}
	return
}
func (g Geometry) Pick(p Plane, x, y int, current [3]int) [3]int {
	c, r, _, sign := p.Axes()
	current[c] = max(0, min(g.Dimensions[c]-1, x))
	if sign < 0 {
		y = g.Dimensions[r] - 1 - y
	}
	current[r] = max(0, min(g.Dimensions[r]-1, y))
	return current
}

var validUID = regexp.MustCompile(`^[0-9]+(\.[0-9]+)+$`)

// ValidUID reports whether a UID has the required numeric component syntax.
func ValidUID(uid string) bool { return validUID.MatchString(uid) }
