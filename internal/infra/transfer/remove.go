package transfer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
)

var managed = regexp.MustCompile(`^set_[0-9a-f]{24}/(IM[0-9]{8}|ARCH[0-9]{8}\.zip)$`)

// Remove is invoked only after explicit confirmation in the UI. A mixed-study ZIP
// cannot be partially deleted without rewriting its original bytes.
func Remove(ctx context.Context, library string, selected []filesystem.Item, limits archive.Limits) error {
	if len(selected) == 0 {
		return errors.New("Selección vacía")
	}
	root, e := os.OpenRoot(library)
	if e != nil {
		return e
	}
	defer root.Close()
	const lock = ".dicom-import.lock"
	if e := root.Mkdir(lock, 0700); e != nil {
		return errors.New("Biblioteca ocupada o de sólo lectura")
	}
	defer root.Remove(lock)
	identity := map[string]os.FileInfo{}
	targets := map[string]map[string]filesystem.Item{}
	for _, i := range selected {
		p := filepath.Join(i.Root, i.Name)
		rel, e := filepath.Rel(library, p)
		if !i.Local || e != nil || !managed.MatchString(filepath.ToSlash(rel)) {
			return errors.New("Sólo se pueden eliminar copias creadas mediante Agregar a biblioteca")
		}
		if targets[p] == nil {
			targets[p] = map[string]filesystem.Item{}
		}
		targets[p][i.Member] = i
	}
	for p, want := range targets {
		rel, _ := filepath.Rel(library, p)
		dir := strings.Split(filepath.ToSlash(rel), "/")[0]
		st, e := root.Lstat(dir)
		if e != nil || !st.IsDir() {
			return errors.New("La ubicación de la copia cambió")
		}
		file, e := root.Lstat(rel)
		if e != nil || !file.Mode().IsRegular() {
			return errors.New("La ubicación de la copia cambió")
		}
		identity[rel] = file
		if _, single := want[""]; !single {
			f, e := root.Open(rel)
			if e != nil {
				return e
			}
			st, e := f.Stat()
			if e != nil {
				f.Close()
				return e
			}
			z, e := archive.Open(f, st.Size(), limits)
			f.Close()
			if e != nil || len(z.Files) != len(want) {
				return errors.New("El ZIP contiene archivos adicionales. Puede quitar su referencia")
			}
		}
		found, _, e := Discover(ctx, []string{p}, limits)
		if e != nil {
			return e
		}
		if len(found) != len(want) {
			return errors.New("El contenedor incluye otros estudios o cambió")
		}
		for _, i := range found {
			before, ok := want[i.Member]
			if !ok || before.ImageKey() != i.ImageKey() {
				return ErrConflict
			}
		}
	}
	tmp := ".dicom-stage-" + rand.Text()
	if e := root.Mkdir(tmp, 0700); e != nil {
		return e
	}
	moved := map[string]string{}
	for rel, before := range identity {
		e = ctx.Err()
		// A one-character destination fails on the 32-bit Wine filesystem.
		staged := filepath.Join(tmp, fmt.Sprintf("COPY%08d", len(moved)+1))
		if e == nil {
			e = root.Rename(rel, staged)
			if e == nil {
				moved[rel] = staged
				after, err := root.Lstat(staged)
				if err != nil || !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
					e = errors.New("La copia cambió durante la operación")
				}
			}
		}
		if e != nil {
			break
		}
	}
	if e == nil {
		e = ctx.Err()
	}
	if e == nil {
		return root.RemoveAll(tmp)
	}
	// Link restores a name exclusively. If the medium cannot create hard links,
	// retain the recoverable files instead of risking an overwrite on rollback.
	for rel, staged := range moved {
		if err := root.Link(staged, rel); err != nil {
			return errors.New("Restauración interrumpida. Conserve la carpeta " + tmp + " de la biblioteca para recuperar las copias")
		}
		if err := root.Remove(staged); err != nil {
			return err
		}
	}
	if err := root.Remove(tmp); err != nil {
		return err
	}
	return e
}
