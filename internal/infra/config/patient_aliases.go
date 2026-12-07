package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type patientAliasesFile struct {
	Version int
	Names   map[string]string
}

// Hashes are lookup keys, not a claim of anonymization. Names remain private data.
func PatientAliasKey(identity string) string {
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:])
}
func ValidPatientName(name string) bool {
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return name == strings.TrimSpace(name) && utf8.ValidString(name) && len(name) <= 128 && !strings.ContainsAny(name, "\r\n\x00")
}
func validPatientAliases(value patientAliasesFile) bool {
	if value.Version != 1 || len(value.Names) > 128 {
		return false
	}
	for key, name := range value.Names {
		raw, e := hex.DecodeString(key)
		if e != nil || len(raw) != 32 || key != strings.ToLower(key) || name == "" || !ValidPatientName(name) {
			return false
		}
	}
	return true
}
func (s *Store) loadPatientAliases() error {
	s.PatientAliases = map[string]string{}
	var file patientAliasesFile
	if e := readJSON(filepath.Join(s.dir, "patient-aliases.json"), 32768, &file); os.IsNotExist(e) {
		return nil
	} else if e != nil || !validPatientAliases(file) {
		return errors.New("Nombres de paciente de Welcome inválidos: se conservan los originales DICOM")
	}
	s.PatientAliases = file.Names
	return nil
}
func (s *Store) SavePatientAliases(names map[string]string) error {
	file := patientAliasesFile{Version: 1, Names: names}
	if !validPatientAliases(file) {
		return errors.New("Nombres de paciente de Welcome inválidos")
	}
	encoded, err := json.MarshalIndent(file, "", "  ")
	if err != nil || len(encoded) > 32768 {
		return errors.New("Nombres de paciente de Welcome exceden32KiB")
	}
	return s.saveFile("patient-aliases.json", encoded)
}
