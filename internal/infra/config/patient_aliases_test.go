package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWelcomePatientAliasPersistence(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	os.WriteFile(exe, nil, 0700)
	s, _ := Open(exe)
	key := PatientAliasKey("issuer\x00patient-id")
	names := map[string]string{key: "Nombre visible"}
	if err := s.SavePatientAliases(names); err != nil {
		t.Fatal(err)
	}
	copy, err := Open(exe)
	if err != nil || copy.PatientAliases[key] != "Nombre visible" {
		t.Fatal("roundtrip", err)
	}
	if s.SavePatientAliases(map[string]string{"raw-identifier": "Name"}) == nil {
		t.Fatal("raw identifier accepted")
	}
	if s.SavePatientAliases(map[string]string{key: "invalid\nname"}) == nil {
		t.Fatal("invalid name accepted")
	}
	large := map[string]string{}
	for i := 0; i < 128; i++ {
		large[PatientAliasKey(fmt.Sprint(i))] = strings.Repeat("<", 128)
	}
	if s.SavePatientAliases(large) == nil {
		t.Fatal("encoded size limit missing")
	}
	if s.SavePatientAliases(map[string]string{}) != nil {
		t.Fatal("reset failed")
	}
	os.WriteFile(filepath.Join(root, "config", "patient-aliases.json"), []byte(`{"Version":2,"Names":{}}`), 0600)
	broken, err := Open(exe)
	if err == nil || len(broken.PatientAliases) != 0 {
		t.Fatal("corrupt config not isolated")
	}
	readonly := t.TempDir()
	os.WriteFile(filepath.Join(readonly, "viewer"), nil, 0700)
	os.WriteFile(filepath.Join(readonly, "config"), nil, 0600)
	fallback, _ := Open(filepath.Join(readonly, "viewer"))
	defer fallback.Close()
	if err := fallback.SavePatientAliases(names); !errors.Is(err, ErrTemporary) {
		t.Fatal("readonly not reported", err)
	}
}
