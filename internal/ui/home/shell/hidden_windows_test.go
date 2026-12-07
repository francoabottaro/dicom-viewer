package shell

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/shared/picker"
)

// REQ-004,007. Hidden DOS attributes apply to both files and directories.
func TestWindowsHiddenEntries(t *testing.T) {
	root := t.TempDir()
	raw, err := os.ReadFile("../../../../testdata/dicom/NATIVE8")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "visible"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"image", "folder"} {
		p := filepath.Join(root, name)
		var err error
		if name == "folder" {
			err = os.Mkdir(p, 0700)
		} else {
			err = os.WriteFile(p, raw, 0600)
		}
		if err != nil {
			t.Fatal(err)
		}
		ptr, err := windows.UTF16PtrFromString(p)
		if err != nil {
			t.Fatal(err)
		}
		attrs, err := windows.GetFileAttributes(ptr)
		if err != nil {
			t.Fatal(err)
		}
		if err = windows.SetFileAttributes(ptr, attrs|windows.FILE_ATTRIBUTE_HIDDEN); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "folder", "nested"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := picker.Entries(root, picker.Files)
	if err != nil || len(entries) != 1 || entries[0].Name() != "visible" {
		t.Fatal("file picker exposed hidden Windows entries", err)
	}
	entries, err = picker.Entries(root, picker.Folders)
	if err != nil || len(entries) != 0 {
		t.Fatal("folder picker exposed a hidden Windows folder", err)
	}
	var items []filesystem.Item
	err = filesystem.Scan(t.Context(), []string{root}, true, archive.Default(), func(p filesystem.Progress) {
		items = append(items, p.Items...)
	})
	if err != nil || len(items) != 1 || items[0].Name != "visible" {
		t.Fatal("recursive scan exposed hidden Windows entries", err)
	}
}
