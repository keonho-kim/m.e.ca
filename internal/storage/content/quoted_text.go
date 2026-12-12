// Purpose: Write bounded JSON string fragments with one reusable encoder and no HTML escaping.
// Pattern: Caller-owned serialization scratch.
// Usage: Complete API documents and streamed original JSON share the same string encoding.
// Related: internal/storage/content/stream_projection.go, internal/serverapi/detail/write_string.go.
package content

import (
	"bytes"
	"encoding/json"
	"io"
)

type QuotedText struct {
	buffer  bytes.Buffer
	encoder *json.Encoder
}

func (w *QuotedText) WritePart(out io.Writer, text string) error {
	if text == "" {
		return nil
	}
	if w.encoder == nil {
		w.encoder = json.NewEncoder(&w.buffer)
		w.encoder.SetEscapeHTML(false)
	}
	w.buffer.Reset()
	if err := w.encoder.Encode(text); err != nil {
		return err
	}
	body := w.buffer.Bytes()
	_, err := out.Write(body[1 : len(body)-2])
	return err
}
