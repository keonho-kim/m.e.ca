// Purpose: Keep streaming raw-payload syntax and integrity checks consistent with bulk restoration.
// Pattern: Content codec contract tests.
// Usage: go test ./internal/storage/content -run TestStreamRaw.
// Related: internal/storage/content/stream_text.go, internal/storage/content/payload.go.
package content

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestStreamRawValidatesTheCompleteJSONValue(t *testing.T) {
	for _, raw := range []string{
		`{"broken":]}`,
		`{"nested":[1,2]`,
		`{"value":"` + strings.Repeat("x", 64<<10) + `\q"}`,
		`{"valid":true} trailing`,
		`[1,2] {"second":true}`,
	} {
		t.Run(raw[:min(len(raw), 20)], func(t *testing.T) {
			body := []byte(raw)
			var codec Codec
			defer codec.Close()
			if _, err := codec.Restore(0, len(body), ID(body), body); err == nil {
				t.Fatal("invalid fixture was accepted by bulk restoration")
			}
			if err := StreamText(t.Context(), 0, len(body), ID(body), bytes.NewReader(body), true, nil, func([]byte) error { return nil }); err == nil {
				t.Fatal("matching digest bypassed complete JSON validation")
			}
		})
	}
}

func TestStreamRawPreservesValidDuplicateNames(t *testing.T) {
	body := []byte(`{"same":1,"same":2,"text":"` + strings.Repeat("large value ", 10000) + `"}`)
	var output bytes.Buffer
	err := StreamText(t.Context(), 0, len(body), ID(body), bytes.NewReader(body), true, nil, func(piece []byte) error {
		_, err := output.Write(piece)
		return err
	})
	if err != nil || !bytes.Equal(output.Bytes(), body) {
		t.Fatalf("a supported raw JSON value changed: %v", err)
	}
}

func TestStreamRawRejectsChangedSourceAndPropagatesCallbackFailure(t *testing.T) {
	body := []byte(`{"text":"` + strings.Repeat("x", 128<<10) + `"}`)
	for _, test := range []struct {
		name string
		size int
		id   string
	}{
		{name: "digest", size: len(body), id: strings.Repeat("0", 64)},
		{name: "short", size: len(body) - 1, id: ID(body)},
		{name: "truncated", size: len(body) + 1, id: ID(body)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := StreamText(t.Context(), 0, test.size, test.id, bytes.NewReader(body), true, nil, func([]byte) error { return nil }); err == nil {
				t.Fatal("changed original was accepted")
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader := cancelPrefixReader{Reader: bytes.NewReader(body), cancel: cancel}
	if err := StreamText(ctx, 0, len(body), ID(body), reader, true, nil, func([]byte) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost: %v", err)
	}
	want := errors.New("consumer stopped")
	if err := StreamText(t.Context(), 0, len(body), ID(body), bytes.NewReader(body), true, nil, func([]byte) error { return want }); !errors.Is(err, want) {
		t.Fatalf("callback failure was lost: %v", err)
	}
}
