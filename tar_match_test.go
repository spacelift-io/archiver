//go:build !windows

package archiver_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/mholt/archiver/v3"
)

func TestTarMatchFnIsAskedForEveryFileType(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	if err := os.Mkdir(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "kept"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(source, "ignored"), 0644); err != nil {
		t.Fatal(err)
	}

	tar := archiver.NewTar()
	tar.MatchFn = func(filePath string) bool {
		return filepath.Base(filePath) != "ignored"
	}
	destination := filepath.Join(t.TempDir(), "archive.tar")
	if err := tar.Archive([]string{source}, destination); err != nil {
		t.Fatal(err)
	}

	var names []string
	err := tar.Walk(destination, func(f archiver.File) error {
		names = append(names, f.Name())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "source" || names[1] != "kept" {
		t.Errorf("expected source and kept in the archive, got %v", names)
	}
}
