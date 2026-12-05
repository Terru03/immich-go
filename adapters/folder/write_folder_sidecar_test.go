package folder

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/simulot/immich-go/internal/assets"
	"github.com/simulot/immich-go/internal/fshelper"
	"github.com/simulot/immich-go/internal/fshelper/osfs"
)

type sidecarReadErrorFS struct {
	fs.FS
	err error
}

func (s sidecarReadErrorFS) Open(name string) (fs.File, error) {
	file, err := s.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return sidecarReadErrorFile{File: file, err: s.err}, nil
}

type sidecarReadErrorFile struct {
	fs.File
	err error
}

func (s sidecarReadErrorFile) Read([]byte) (int, error) { return 0, s.err }

func TestWriteAssetReportsXMPErrorAlongsideSuccessfulJSON(t *testing.T) {
	t.Setenv("IMMICHGO_TEMPDIR", t.TempDir())
	dest := t.TempDir()
	writer, err := NewLocalAssetWriter(osfs.DirFS(dest), dest)
	if err != nil {
		t.Fatal(err)
	}
	source := fstest.MapFS{
		"photo.jpg": {Data: []byte("photo bytes")},
		"photo.xmp": {Data: []byte("sidecar bytes")},
	}
	readErr := errors.New("XMP source read failed")
	asset := assets.Asset{
		File:            fshelper.FSName(source, "photo.jpg"),
		NameInfo:        assets.NameInfo{Base: "photo.jpg"},
		FromSideCar:     &assets.Metadata{File: fshelper.FSName(sidecarReadErrorFS{FS: source, err: readErr}, "photo.xmp")},
		FromApplication: &assets.Metadata{Description: "Metadata available from Immich"},
	}
	t.Cleanup(func() { _ = asset.Close() })

	if err := writer.WriteAsset(context.Background(), &asset); !errors.Is(err, readErr) {
		t.Errorf("WriteAsset() = %v; want %v", err, readErr)
	}
	if _, err := os.Stat(filepath.Join(dest, "no-date", "photo.jpg.JSON")); err != nil {
		t.Errorf("independent JSON sidecar was not saved: %v", err)
	}
}
