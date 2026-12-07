package transfer

import "errors"

// Message formats known storage failures without exposing temporary file names.
func Message(err error) string {
	switch {
	case errors.Is(err, ErrSpace) || diskFull(err):
		return ErrSpace.Error()
	case errors.Is(err, fileTooLarge):
		return "El archivo supera el tamaño máximo permitido por el sistema de archivos de destino"
	default:
		return err.Error()
	}
}
