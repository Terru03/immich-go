package assets

import (
	"io"
	"testing"
	"testing/fstest"

	"github.com/simulot/immich-go/internal/fshelper"
)

func TestStreamedAssetCanReopenAfterClose(t *testing.T) {
	t.Setenv("IMMICHGO_TEMPDIR", t.TempDir())
	source := fstest.MapFS{"photo.jpg": {Data: []byte("photo bytes")}}
	a := Asset{File: fshelper.FSName(source, "photo.jpg")}
	t.Cleanup(func() { _ = a.Close() })

	for i := 0; i < 2; i++ {
		file, err := a.OpenFile()
		if err != nil {
			t.Fatalf("open %d: %v", i+1, err)
		}
		got, err := io.ReadAll(file)
		if closeErr := file.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil || string(got) != "photo bytes" {
			t.Fatalf("read %d: %q, %v", i+1, got, err)
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}
