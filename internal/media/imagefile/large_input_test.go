// Purpose: Accept large compressed image snapshots without changing their contents.
// Pattern: Decoder and snapshot ownership boundary test.
// Usage: go test ./internal/media/imagefile -run TestLargeCompressedImage.
// Related: internal/media/imagefile/decode.go, internal/agent/media/image.go.
package imagefile

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
)

func TestLargeCompressedImagePreservesContents(t *testing.T) {
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewGray(image.Rect(0, 0, 1, 1)), nil); err != nil {
		t.Fatal(err)
	}
	// A small JPEG with trailing padding isolates the compressed-byte ceiling
	// without allocating a large raster in the test.
	data := make([]byte, 33<<20)
	copy(data, encoded.Bytes())
	value, err := Decode(t.Context(), "large.jpg", data)
	if err != nil || value.Width != 1 || len(value.Data) != len(data) {
		t.Fatal("larger compressed snapshot rejected", err)
	}
	if !bytes.Equal(value.Data, data) {
		t.Fatal("compressed image content changed")
	}
}
