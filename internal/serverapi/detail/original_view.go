// Purpose: Stream selected original tool fields and safe field lists through the shared masking boundary.
// Pattern: Public view projection over a verified original stream.
// Usage: Cold API detail reads avoid hydrating unrelated large JSON values.
// Related: internal/serverapi/detail/cache.go, internal/serverapi/detail/field_scan.go, internal/storage/content/stream_projection.go.
package detail

import (
	"context"
	"encoding/json"
	"io"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/storage/content"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func writeOriginalView(ctx context.Context, out io.Writer, original history.Original, request Request) error {
	if request.Source.Field == "" && !request.Source.ListFields {
		return content.StreamMasked(ctx, out, original.JSON, original.Stream, request.NewMask)
	}
	if request.NewMask == nil {
		return fault.Errorf(diag.DetailMaskFactoryRequired)
	}
	if !original.JSON {
		return fault.New(diag.NotFound, diag.ServerToolDetailWasNotFound)
	}
	if request.Source.ListFields {
		scan := toolFieldScan{ctx: ctx, list: true}
		if err := original.Stream(ctx, scan.write); err != nil {
			return err
		}
		keys, err := scan.finish()
		if err != nil {
			return err
		}
		for _, key := range keys {
			if request.NewMask()(key, true) != key {
				keys = []string{}
				break
			}
		}
		body, err := json.Marshal(keys)
		if err != nil {
			return err
		}
		_, err = out.Write(body)
		return err
	}
	pump := func(ctx context.Context, emit func([]byte) error) error {
		scan := toolFieldScan{ctx: ctx, field: request.Source.Field, emit: emit}
		if err := original.Stream(ctx, scan.write); err != nil {
			return err
		}
		_, err := scan.finish()
		return err
	}
	return content.StreamJSONText(ctx, out, pump, request.NewMask)
}
