// Purpose: Reconstruct a command original from its existing logs only at the durable commit boundary.
// Pattern: Deferred projection with request-shared memory admission.
// Usage: The runtime requests Capture before recording and acknowledges it after persistence.
// Related: internal/tools/local/command_archive.go, internal/tools/local/command_live.go.
package local

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"

	"io"
	"os"
	"syscall"
	"unicode/utf8"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/tools/local/process"

	// CommandCapture does not create another full-output file beside the readable logs.
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (e *Executor) CommandCapture(ctx context.Context, id string) (json.RawMessage, error) {
	if _, err := e.commands.Done(id); err != nil {
		return nil, nil
	}
	result, err := e.readCommandResult(id)
	if err != nil {
		return nil, err
	}
	var output process.Output
	if err = json.Unmarshal(result.Content, &output); err != nil {
		return nil, err
	}
	if output.StdoutPath == "" && output.StderrPath == "" {
		return nil, nil
	}
	if output.StdoutCapturedBytes < 0 || output.StderrCapturedBytes < 0 || output.StdoutCapturedBytes > maxArtifactBytes || output.StderrCapturedBytes > maxArtifactBytes {
		return nil, faults.Errorf(diagcatalog.LocalInvalidCapturedLogSize)
	}
	size := int64(output.StdoutCapturedBytes) + int64(output.StderrCapturedBytes)
	release, err := e.commands.ProjectionBudget().Acquire(ctx, size)
	if err != nil {
		return nil, err
	}
	c := e.liveOutputs.command(id)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.captureRelease != nil {
		release()
		return nil, faults.Errorf(diagcatalog.LocalCommandOutputIsAlreadyBorrowedForCommit)
	}
	body, err := captureJSON(ctx, output)
	if err != nil {
		release()
		return nil, err
	}
	c.captureRelease = release
	return body, nil
}

// Encode directly into the journal value. Neither channel needs a full intermediate string.
func captureJSON(ctx context.Context, out process.Output) ([]byte, error) {
	paths := [2]string{out.StdoutPath, out.StderrPath}
	out.StdoutPath, out.StderrPath = "", ""
	texts := [2]string{out.Stdout, out.Stderr}
	out.Stdout, out.Stderr = "", ""
	meta, err := jsonv2.Marshal(struct {
		process.Output
		Stdout string `json:"Stdout,omitempty"`
		Stderr string `json:"Stderr,omitempty"`
	}{Output: out})
	if err != nil {
		return nil, err
	}
	size := out.StdoutCapturedBytes + out.StderrCapturedBytes
	b := make([]byte, 0, len(meta)+size+size/16+64)
	b = append(b, meta[:len(meta)-1]...)
	for i, key := range []string{`,"Stdout":`, `,"Stderr":`} {
		b = append(b, key...)
		if paths[i] == "" {
			b, _ = jsontext.AppendQuote(b, texts[i])
			continue
		}
		expected := out.StdoutCapturedBytes
		if i == 1 {
			expected = out.StderrCapturedBytes
		}
		b, err = appendCapture(ctx, b, paths[i], expected)
		if err != nil {
			return nil, err
		}
	}
	return append(b, '}'), nil
}

func appendCapture(ctx context.Context, b []byte, path string, expected int) (result []byte, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if expected < 0 || expected > maxArtifactBytes {
		return nil, faults.Errorf(diagcatalog.LocalInvalidCapturedLogSize)
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() != int64(expected) {
		return nil, faults.Errorf(diagcatalog.LocalCapturedLogChangedBeforeItsDurableRecord)
	}
	b = append(b, '"')
	buffer := make([]byte, 64<<10)
	var quoted []byte
	left, carry := expected, 0
	for left > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := io.ReadFull(file, buffer[carry:carry+min(len(buffer)-carry, left)])
		if err != nil {
			return nil, errors.Join(err, faults.Errorf(diagcatalog.LocalCapturedLogChangedWhileReading))
		}
		left -= n
		total := carry + n
		end := total
		if left > 0 {
			start := total - 1
			for start > 0 && total-start < utf8.UTFMax && !utf8.RuneStart(buffer[start]) {
				start--
			}
			if !utf8.FullRune(buffer[start:total]) {
				end = start
			}
		}
		// AppendQuote preserves the existing replacement policy for malformed UTF-8.
		quoted, _ = jsontext.AppendQuote(quoted[:0], buffer[:end])
		b = append(b, quoted[1:len(quoted)-1]...)
		carry = copy(buffer, buffer[end:total])
	}
	after, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, after) || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return nil, faults.Errorf(diagcatalog.LocalCapturedLogChangedWhileReading)
	}
	b = append(b, '"')
	return b, ctx.Err()
}
