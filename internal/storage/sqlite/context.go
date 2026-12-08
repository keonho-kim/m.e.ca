// Purpose: Load every uncompacted model message in chronological order without a newest-record cutoff.
// Pattern: Repository projection.
// Usage: The agent journal supplies a committed compaction timeline boundary and a byte budget.
// Related: internal/storage/sqlite/messages.go, internal/agent/run/context.go.
package sqlite

import (
	"bytes"
	"context"
	"math"

	json "github.com/goccy/go-json"

	"github.com/keonho-kim/meca/internal/agent/memory"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (s *Store) ContextMessages(ctx context.Context, session string, after int64, maxBytes int, images bool, reserve func(int) error) (messages []modelapi.Message, err error) {
	return s.ContextMessagesSelected(ctx, session, after, maxBytes, images, reserve, nil)
}

// ContextMessagesSelected projects released code results before their large
// payloads can be hydrated or charged to the model-context reservation.
func (s *Store) ContextMessagesSelected(ctx context.Context, session string, after int64, maxBytes int, images bool, reserve func(int) error, released []string) (messages []modelapi.Message, err error) {
	if err := s.checkSession(session); err != nil {
		return nil, err
	}
	if after < 0 || maxBytes < 1 {
		return nil, faults.Errorf(diagcatalog.SqliteInvalidConversationContextBounds)
	}
	overBudget := func() error {
		return &modelapi.ContextLimitError{Cause: faults.Errorf(diagcatalog.SqliteUncompactedConversationExceedsBytesNoMessagesWere, maxBytes)}
	}
	completed, err := s.lastCompletedDecision(ctx, math.MaxInt64)
	if err != nil {
		return nil, err
	}
	total := 0
	releasedIDs := make(map[string]bool, len(released))
	for _, id := range released {
		releasedIDs[id] = true
	}
	for {
		page, err := s.decisionPage(ctx, completed, after, false)
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return messages, nil
		}
		needed := total
		selectedFields := make([]map[string]bool, len(page))
		selectedReleased := make([]bool, len(page))
		releasedContentBytes := make([]int, len(page))
		for i, record := range page {
			if len(releasedIDs) > 0 {
				var identity struct {
					ID       string `json:"id"`
					Role     string `json:"role"`
					ToolName string `json:"tool_name"`
				}
				if err := json.Unmarshal(record.body, &identity); err != nil {
					return nil, err
				}
				if releasedIDs[identity.ID] && identity.Role == "tool" && identity.ToolName == "codemode" {
					selectedReleased[i] = true
					releasedContentBytes[i] = len(memory.ReleasedResult) + len(" Source ID: ") + len(identity.ID)
					selectedFields[i], err = recordFieldsWithoutBody(record.body)
					if err != nil {
						return nil, err
					}
					continue
				}
			}
			if !images {
				selectedFields[i], err = textContextFields(record.body)
				if err != nil {
					return nil, err
				}
			}
		}
		sizes, sizeErr := s.contextReadSizes(ctx, page, selectedFields)
		if sizeErr != nil {
			return nil, sizeErr
		}
		for i, size := range sizes {
			if selectedReleased[i] {
				size += releasedContentBytes[i]
			}
			if size > maxBytes-needed {
				return nil, overBudget()
			}
			needed += size
		}
		if reserve != nil {
			if err := reserve(needed); err != nil {
				return nil, err
			}
		}

		var shared map[string]string
		if s.room != nil {
			neededPage := make([]storedRecord, 0, len(page))
			for i, record := range page {
				if !selectedReleased[i] {
					neededPage = append(neededPage, record)
				}
			}
			shared, err = s.sharedContext(ctx, neededPage)
			if err != nil {
				return nil, err
			}
		}
		for i, record := range page {
			fields := selectedFields[i]
			if fields == nil && total+record.size > maxBytes {
				return nil, overBudget()
			}

			message, bodyBytes, err := s.contextRecord(ctx, record, fields, shared)
			if err != nil {
				return nil, err
			}
			message.TransientObservation = record.transientObservation
			if selectedReleased[i] {
				message.Content = memory.ReleasedResult + " Source ID: " + message.ID
				message.Images = nil
				bodyBytes += len(message.Content)
			}
			size := record.size
			if selectedReleased[i] {
				size = bodyBytes
			} else if fields != nil {
				message.Content += modelapi.ImageOmissionNotice
				size = bodyBytes + len(modelapi.ImageOmissionNotice)
			}
			total += size
			if total > maxBytes {
				return nil, overBudget()
			}
			if err := message.Check(); err != nil {
				return nil, err
			}
			messages = append(messages, message)
			after = record.sequence
		}
	}
}

func recordFieldsWithoutBody(body []byte) (map[string]bool, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	fields := make(map[string]bool, len(root))
	for key := range root {
		if key != "content" && key != "images" {
			fields[key] = true
		}
	}
	return fields, nil
}

func textContextFields(body []byte) (map[string]bool, error) {
	// The fast path does not parse ordinary text records a second time. A possible
	// key match is always confirmed structurally before any field is excluded.
	if !bytes.Contains(body, []byte(`"images"`)) {
		return nil, nil
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	var pictures []struct{}
	if raw := root["images"]; raw != nil {
		if string(raw) == "null" {
			pictures = make([]struct{}, 1)
		} else {
			if err := json.Unmarshal(raw, &pictures); err != nil {
				return nil, err
			}
		}
	}
	if len(pictures) == 0 {
		return nil, nil
	}
	fields := make(map[string]bool, len(root)-1)
	for key := range root {
		if key != "images" {
			fields[key] = true
		}
	}
	return fields, nil
}
