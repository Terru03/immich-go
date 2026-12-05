package fshelper_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/simulot/immich-go/internal/fshelper"
	"github.com/simulot/immich-go/internal/fshelper/osfs"
)

func TestWriteFilePreservesAnExistingArchiveTarget(t *testing.T) {
	dir := t.TempDir()
	name := "photo.jpg"
	path := filepath.Join(dir, name)
	const original = "existing photo bytes"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	source := strings.NewReader("new")
	if err := fshelper.WriteFile(osfs.DirFS(dir), name, source); !errors.Is(err, fs.ErrExist) {
		t.Errorf("write to existing target = %v; want ErrExist", err)
	}
	if source.Len() != len("new") {
		t.Error("write to existing target consumed the input")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != original {
		t.Fatalf("existing target = %q, %v; want %q", got, err, original)
	}
}
