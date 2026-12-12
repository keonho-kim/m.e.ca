// Purpose: Verify payload identity, encoding and exact restoration.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/storage/sqlite.
// Related: internal/storage/sqlite/events.go, internal/storage/sqlite/messages.go, internal/storage/sqlite/export.go.
package sqlite

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestPayloadDeduplicatedAndRestored(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx, id := context.Background(), s.Session().ID
	text := strings.Repeat("long shared reasoning\n", 10000)
	for range 3 {
		if err := s.RecordEvent(ctx, id, runrecord.Event{Kind: "thinking", Thinking: text}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AppendMessage(ctx, id, modelapi.Message{Role: "assistant", Content: "answer", Reasoning: text}); err != nil {
		t.Fatal(err)
	}
	var count, bytesStored int
	if err := s.db.QueryRow("SELECT COUNT(*),SUM(length(body)) FROM payloads").Scan(&count, &bytesStored); err != nil {
		t.Fatal(err)
	}
	if count != 1 || bytesStored >= len(text)/4 {
		t.Fatalf("count=%d stored=%d", count, bytesStored)
	}
	page, _, err := s.Timeline(ctx, id, 0, 10)
	if err != nil || len(page) != 4 || page[0].Event.Thinking != text || page[3].Message.Content != "answer" || page[3].Message.Reasoning != "" {
		t.Fatal("round trip failed", err)
	}
	messages, err := s.ContextMessages(ctx, id, 0, 1<<20, true, nil)
	if err != nil || len(messages) != 1 || messages[0].Reasoning != text {
		t.Fatal("model history lost full reasoning", err)
	}
	var output bytes.Buffer
	if err := s.Export(ctx, id, &output); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(&output)
	for range 4 {
		var record struct{ Body json.RawMessage }
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(record.Body, []byte("long shared reasoning")) {
			t.Fatal("export omitted payload")
		}
	}
}

func TestPayloadKeepsNativeArgumentBytes(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx, id := context.Background(), s.Session().ID
	args := json.RawMessage(fmt.Sprintf(`{"path":"a.go","content":%q}`, strings.Repeat("source", 10000)))
	call := toolapi.Call{ID: "call_payload", Name: "write_file", Arguments: args}
	if err := s.AppendMessage(ctx, id, modelapi.Message{Role: "assistant", Calls: []toolapi.Call{call}}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordEvent(ctx, id, runrecord.Event{Kind: "tool_succeeded", Call: &call, CallID: call.ID}); err != nil {
		t.Fatal(err)
	}
	page, _, err := s.Timeline(ctx, id, 0, 10)
	if err != nil || len(page) != 1 || page[0].Event.Call == nil || bytes.Contains(page[0].Event.Call.Arguments, []byte("source")) {
		t.Fatal("display loaded hidden source arguments", err)
	}
	messages, err := s.ContextMessages(ctx, id, 0, 1<<20, true, nil)
	if err != nil || len(messages) != 1 || !bytes.Equal(messages[0].Calls[0].Arguments, args) {
		t.Fatal("canonical native argument bytes changed", err)
	}
	var exported bytes.Buffer
	if err = s.Export(ctx, id, &exported); err != nil || !bytes.Contains(exported.Bytes(), []byte("sourcesource")) {
		t.Fatal("export lost native argument content", err)
	}
	if _, err := s.db.Exec("UPDATE payloads SET body=x'00'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ContextMessages(ctx, id, 0, 1024*1024, true, nil); err == nil {
		t.Fatal("corrupt payload accepted")
	}
}

func TestToolPayloadSharesOneOriginal(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	input := make([]byte, 64<<10)
	if _, err := rand.New(rand.NewSource(1)).Read(input); err != nil {
		t.Fatal(err)
	}
	output, err := json.Marshal(map[string]string{"body": base64.StdEncoding.EncodeToString(input)})
	if err != nil {
		t.Fatal(err)
	}
	call := toolapi.Call{ID: "call_one", Name: "load_skill", Arguments: json.RawMessage(`{"id":"project:review"}`)}
	message := modelapi.Message{Role: "tool", ToolName: call.Name, ToolCallID: call.ID, Content: string(output)}
	event := runrecord.Event{Kind: "tool_succeeded", CallID: call.ID, Call: &call, Output: output}
	if err := store.Commit(t.Context(), store.Session().ID, []runrecord.Entry{{Message: &message}, {Event: &event}}); err != nil {
		t.Fatal(err)
	}
	var count, raw, stored int
	if err := store.db.QueryRowContext(t.Context(), "SELECT COUNT(*),SUM(raw_bytes),SUM(length(body)) FROM payloads").Scan(&count, &raw, &stored); err != nil {
		t.Fatal(err)
	}
	t.Logf("single tool result %d bytes: %d distinct payloads, %d raw bytes, %d stored bytes", len(output), count, raw, stored)
	if count != 1 {
		t.Fatalf("same semantic tool output stored in %d distinct payload representations", count)
	}
}

func TestPayloadZstandardStorageAndReopen(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	text := strings.Repeat("payload line\n", 10000)
	if err := s.RecordEvent(context.Background(), s.Session().ID, runrecord.Event{Kind: "thinking", Thinking: text}); err != nil {
		t.Fatal(err)
	}
	var codec int
	if err := s.db.QueryRow("SELECT codec FROM payloads").Scan(&codec); err != nil || codec != 2 {
		t.Fatal("expected Zstandard payload", codec, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := connect(context.Background(), s.path, false)
	if err != nil {
		t.Fatal(err)
	}
	reopened := &Store{db: db, path: s.path, session: s.session}
	t.Cleanup(func() { reopened.Close() })
	page, _, err := reopened.Timeline(context.Background(), s.Session().ID, 0, 10)
	if err != nil || len(page) != 1 || page[0].Event.Thinking != text {
		t.Fatal("stored payload not restored after reopening", err)
	}
}

func TestCapturedOutputIsDurableAndExcludedFromProjections(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	id := store.Session().ID
	capture, _ := json.Marshal(map[string]string{"Stdout": strings.Repeat("full-captured-output\n", 10000)})
	if err = store.RecordEvent(ctx, id, runrecord.Event{Kind: "tool_succeeded", Capture: capture, Output: json.RawMessage(`{"Stdout":"excerpt"}`)}); err != nil {
		t.Fatal(err)
	}
	page, _, err := store.Timeline(ctx, id, 0, 10)
	if err != nil || len(page) != 1 || len(page[0].Event.Capture) != 0 {
		t.Fatalf("capture leaked into terminal projection: %v", err)
	}
	var exported bytes.Buffer
	if err = store.Export(ctx, id, &exported); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(exported.String(), "full-captured-output") {
		t.Fatal("original capture was not retained")
	}
}
