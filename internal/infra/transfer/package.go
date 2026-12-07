package transfer

import (
	"debug/buildinfo"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"dicomviewer"
	"dicomviewer/assets"
	"dicomviewer/internal/infra/platform"
)

const Version = "0.1.1"

func viewerFiles(o Options) ([]payload, error) {
	target := o.Target
	if target == "" {
		target = runtime.GOOS + "/" + runtime.GOARCH
	}
	bin := o.Binary
	if bin == "" {
		if target != runtime.GOOS+"/"+runtime.GOARCH {
			return nil, errors.New("Seleccione el binario local de la plataforma solicitada")
		}
		var e error
		bin, e = os.Executable()
		if e != nil {
			return nil, e
		}
	}
	bin, e := platform.ResolveExecutable(bin)
	if e != nil {
		return nil, e
	}
	bundle := ""
	if strings.HasPrefix(target, "darwin/") {
		if strings.HasSuffix(bin, ".app") {
			bundle = bin
			entries, e := os.ReadDir(filepath.Join(bundle, "Contents", "MacOS"))
			if e != nil || len(entries) != 1 {
				return nil, errors.New("Bundle macOS inválido")
			}
			bin = filepath.Join(bundle, "Contents", "MacOS", entries[0].Name())
		} else {
			bundle = filepath.Dir(filepath.Dir(filepath.Dir(bin)))
			if !strings.HasSuffix(bundle, ".app") {
				return nil, errors.New("Seleccione la aplicación .app completa")
			}
		}
	}
	info, e := buildinfo.ReadFile(bin)
	if e != nil || info.Path != "dicomviewer/cmd/viewer" {
		return nil, errors.New("El archivo no contiene el visor DICOM del proyecto")
	}
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if settings["GOOS"]+"/"+settings["GOARCH"] != target {
		return nil, errors.New("La arquitectura del visor no coincide con el destino")
	}
	add := func(file, name string) (payload, error) {
		st, e := os.Lstat(file)
		if e != nil || !st.Mode().IsRegular() {
			return payload{}, errors.New("El paquete contiene un recurso que no se puede preservar")
		}
		return payload{name: "DICOMViewer/" + name, mode: st.Mode().Perm(), size: st.Size(), open: func() (io.ReadCloser, error) { return os.Open(file) }}, nil
	}
	var out []payload
	if bundle != "" {
		e = filepath.WalkDir(bundle, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(bundle, p)
			if e != nil {
				return e
			}
			entry, e := add(p, "DICOM Viewer.app/"+filepath.ToSlash(rel))
			if e == nil {
				out = append(out, entry)
			}
			return e
		})
		if e != nil {
			return nil, e
		}
	} else {
		name := "DICOMViewer"
		if strings.HasPrefix(target, "windows/") {
			name += ".exe"
		}
		p, e := add(bin, name)
		if e != nil {
			return nil, e
		}
		p.mode = 0755
		out = append(out, p)
	}
	readme := "DICOM Portable Viewer " + Version + "\nPlataforma: " + target + "\n" +
		"Descomprima la carpeta completa, ejecute el visor y seleccione un estudio en Mi biblioteca.\n" +
		"Contiene información médica identificable. Consulte el archivo LICENSE.\n\n" +
		"Licencias de componentes\n" + assets.Notices
	out = append(out,
		fromBytes("DICOMViewer/README.txt", []byte(readme)),
		fromBytes("DICOMViewer/LICENSE", []byte(dicomviewer.License)),
	)
	return out, nil
}
