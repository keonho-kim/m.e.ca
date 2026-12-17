// Purpose: Read bounded text and directory pages through the existing file boundary.
// Pattern: One-shot read operation.
// Usage: Executor.Prepare creates an inspection for read_file or list_directory.
// Related: internal/tools/local/paths.go, internal/fileview/directory.go, internal/redaction/range.go.
package local

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"syscall"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/fileview"
	"github.com/keonho-kim/meca/internal/redaction"
	"github.com/keonho-kim/meca/internal/tools/result"
)

type inspection struct{ operation }
type filePage struct {
	Path     string `json:"path"`
	Status   string `json:"status"`
	Size     int64  `json:"size"`
	Revision string `json:"revision,omitempty"`
	Content  string `json:"content"`
	Next     int64  `json:"next_offset,omitempty"`
}

func (op *inspection) Execute(ctx context.Context) (tool.Result, error) {
	if err := op.claim(ctx); err != nil {
		return tool.Result{}, err
	}
	in := op.input
	if op.spec.Name == "list_directory" {
		if in.Path == "" {
			in.Path = "."
		}
		if in.Limit == nil || *in.Limit == 0 {
			in.Limit = new(100)
		}
		if in.Offset == nil {
			in.Offset = new(0)
		}
		page, err := op.executor.Files.Directory(ctx, op.scope, in.Path, *in.Offset, *in.Limit, in.Revision)
		status := "ok"
		if errors.Is(err, os.ErrNotExist) {
			status = "missing"
		} else if err != nil {
			return tool.Result{}, err
		}
		if page.Entries == nil {
			page.Entries = []fileview.Entry{}
		}
		for i := range page.Entries {
			page.Entries[i].Name = op.executor.redact(page.Entries[i].Name)
		}
		body := map[string]any{"status": status, "entries": page.Entries, "revision": page.Revision}
		if page.More {
			body["next_offset"] = *in.Offset + *in.Limit
		}
		return result.Encode(body, "Directory "+status)
	}
	page, err := op.read(ctx, in.Path, 128<<10)
	if err != nil {
		return tool.Result{}, err
	}
	return result.Encode(page, "File "+page.Status)
}

func (op *inspection) read(ctx context.Context, path string, limit int) (page filePage, err error) {
	e := op.executor
	page.Path = e.redact(path)
	if err = ctx.Err(); err != nil {
		return page, err
	}
	target, err := e.resolve(op.scope, path)
	if err != nil {
		return page, err
	}
	f, err := target.root.OpenFile(target.relative, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, os.ErrNotExist) {
		page.Status = "missing"
		return page, nil
	}
	if err != nil {
		return page, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return page, err
	}
	if !info.Mode().IsRegular() {
		page.Status = "not_file"
		return page, nil
	}
	page.Revision = fileview.MetadataRevision(info)
	page.Size = info.Size()
	in := op.input
	if in.Revision != "" && in.Revision != page.Revision {
		page.Status = "changed"
		return page, nil
	}
	var start int64
	if in.Offset != nil {
		start = int64(*in.Offset)
	}
	if start > page.Size {
		return page, fault.Errorf(diag.InvalidFileOffset)
	}
	line := 1
	if in.StartLine > 1 || (start > 0 && in.EndLine > 0) {
		reader := bufio.NewReaderSize(f, 32<<10)
		var pos int64
		for pos < start || line < in.StartLine {
			if err := ctx.Err(); err != nil {
				return page, err
			}
			part, readErr := reader.ReadSlice('\n')
			if readErr != nil && readErr != bufio.ErrBufferFull && readErr != io.EOF {
				return page, readErr
			}
			pos += int64(len(part))
			if in.Offset != nil && pos > start {
				break
			}
			if readErr == nil {
				line++
			}
			if readErr == io.EOF {
				break
			}
		}
		if in.Offset == nil {
			start = pos
		}
	}
	const margin = redaction.MaxCredentialBytes
	base := max(0, start-margin)
	end := min(start+int64(limit), page.Size)
	data := make([]byte, min(page.Size, end+margin)-base)
	if _, err = f.ReadAt(data, base); err != nil {
		return page, err
	}
	current, err := e.resolve(op.scope, path)
	if err != nil {
		return page, err
	}
	now, err := current.root.Stat(current.relative)
	if err != nil {
		return page, err
	}
	if current.absolute != target.absolute || !os.SameFile(info, now) || fileview.MetadataRevision(now) != page.Revision {
		page.Status = "changed"
		return page, nil
	}
	lo, hi := int(start-base), int(end-base)
	if hi < len(data) {
		for hi > lo && !utf8.RuneStart(data[hi]) {
			hi--
		}
	}
	if lo < len(data) && !utf8.RuneStart(data[lo]) && start > 0 {
		return page, fault.Errorf(diag.InvalidFileOffset)
	}
	if hi == lo && end > start || !utf8.Valid(data[lo:hi]) || bytes.IndexByte(data[lo:hi], 0) >= 0 {
		page.Status = "binary"
		return page, nil
	}
	if in.EndLine > 0 {
		pos := lo
		for line <= in.EndLine && pos < hi {
			i := bytes.IndexByte(data[pos:hi], '\n')
			if i < 0 {
				break
			}
			pos += i + 1
			line++
		}
		if line > in.EndLine {
			hi = pos
		}
	}
	page.Status = "ok"
	if base+int64(hi) < page.Size && (in.EndLine == 0 || line <= in.EndLine) {
		page.Next = base + int64(hi)
	}
	text := string(data)
	if e.redactRange != nil {
		page.Content, err = e.redactRange(text, lo, hi)
	} else if e.redact(text) != text && (lo != 0 || hi != len(text)) {
		page.Content = "[redacted]"
	} else {
		page.Content = e.redact(text[lo:hi])
	}
	return page, err
}
