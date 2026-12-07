package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Both letters are test aliases for the same removable volume.
func TestDriveLetter(t *testing.T) {
	a, b := os.Getenv("DICOM_TEST_DRIVE_A"), os.Getenv("DICOM_TEST_DRIVE_B")
	if a == "" || b == "" {
		t.Skip("requires two drive letters for an isolated test volume")
	}
	dir, e := os.MkdirTemp(a, "estudios-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "visor.exe")
	if e = os.WriteFile(exe, nil, 0700); e != nil {
		t.Fatal(e)
	}
	s, e := Open(exe)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Choose(filepath.Join(dir, "Unidad Ñ")); e != nil {
		t.Fatal(e)
	}
	moved := filepath.Join(b, filepath.Base(dir))
	s, e = Open(filepath.Join(moved, "visor.exe"))
	if e != nil || s.LibraryPath() != filepath.Join(moved, "Unidad Ñ") {
		t.Fatal(s, e)
	}
}

// REQ-027. Discovery uses the confirmed executable location even on Windows
// volumes whose final path cannot be obtained through EvalSymlinks.
func TestMappedExecutableLocation(t *testing.T) {
	root := os.Getenv("DICOM_TEST_MAPPED_PATH")
	if root == "" {
		t.Skip("requires a mapped test volume")
	}
	base, err := os.MkdirTemp(root, "USB Ñ ")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(base)
	exe := filepath.Join(base, "Visor.exe")
	if err := os.WriteFile(exe, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(exe)
	if s.LibraryPath() != filepath.Join(base, "studies") {
		t.Fatalf("wrong relative library %q", s.LibraryPath())
	}
}
