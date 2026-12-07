package transfer

import (
	"errors"
	"io"
	"os"
	"testing"
)

type brokenDestination struct{ err error }

func (w brokenDestination) Write([]byte) (int, error) { return 0, w.err }

// REQ-029,032,040. A failed output during metadata verification must retain
// its cause; all input bytes come from a real DICOM fixture.
func TestCopyHeaderWriteError(t *testing.T) {
	items := fixtures(t)
	files, err := entries(t.Context(), items[:1], Options{Format: Folder})
	if err != nil {
		t.Fatal(err)
	}
	cause := &os.PathError{Op: "write", Path: "output", Err: io.ErrClosedPipe}
	_, err = copyEntry(t.Context(), brokenDestination{cause}, files[0])
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("lost output failure", err)
	}
	if Message(ErrSpace) != ErrSpace.Error() || Message(cause) != cause.Error() || Message(&os.PathError{Op: "write", Path: "output", Err: fileTooLarge}) != "El archivo supera el tamaño máximo permitido por el sistema de archivos de destino" {
		t.Fatal("storage error mapping")
	}
}
