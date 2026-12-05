package assets

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/simulot/immich-go/internal/fshelper"
	"github.com/simulot/immich-go/internal/fshelper/hash"
)

func TestOpenFileKeepsTheDeclaredChecksum(t *testing.T) {
	t.Setenv("IMMICHGO_TEMPDIR", t.TempDir())
	source := fstest.MapFS{"photo.jpg": {Data: []byte("photo bytes")}}
	asset := Asset{
		File:     fshelper.FSName(source, "photo.jpg"),
		Checksum: "declared-checksum",
	}
	t.Cleanup(func() { _ = asset.Close() })

	file, err := asset.OpenFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if asset.Checksum != "declared-checksum" {
		t.Fatalf("OpenFile changed the declared checksum to %q", asset.Checksum)
	}
}

func TestOpenFileWithChecksumReturnsTheCachedChecksum(t *testing.T) {
	t.Setenv("IMMICHGO_TEMPDIR", t.TempDir())
	const data = "photo bytes"
	want, err := hash.Base64Encode(hash.GetSHA1Hash(strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	asset := Asset{File: fshelper.FSName(fstest.MapFS{"photo.jpg": {Data: []byte(data)}}, "photo.jpg")}
	t.Cleanup(func() { _ = asset.Close() })

	for i := 0; i < 2; i++ {
		file, checksum, err := asset.OpenFileWithChecksum()
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if checksum != want {
			t.Fatalf("read %d checksum = %q; want %q", i+1, checksum, want)
		}
	}
	if asset.Checksum != "" {
		t.Fatal("opening the stream populated the declared checksum")
	}
	if checksum, err := asset.GetChecksum(); err != nil || checksum != want {
		t.Fatalf("GetChecksum() = %q, %v; want %q", checksum, err, want)
	}
}
