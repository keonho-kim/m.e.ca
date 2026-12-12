// Purpose: Verify recovery from transient failures without replaying uncertain effects.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/provider/transport.
// Related: internal/provider/transport/retry.go, internal/provider/transport/errors.go.
package transport

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
)

func TestAttemptsReturnsPermanentErrorsWithoutReplay(t *testing.T) {
	for _, cause := range []error{
		ParseError(401, []byte(`{"error":"invalid key"}`), ""),
		ParseError(400, []byte(`{"error":{"code":"context_length_exceeded"}}`), ""),
		&modelapi.OutputLimitError{Reason: "output token limit"},
		&modelapi.ToolCallError{Detail: "invalid arguments"},
	} {
		c := New("", "")
		attempts := 0
		err := c.Attempts(context.Background(), func() error { attempts++; return cause }, nil)
		c.Close()
		if err == nil || attempts != 1 {
			t.Fatalf("%T: attempts=%d error=%v", cause, attempts, err)
		}
	}
}

func TestAttemptsTransientFailureRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, status := range []int{429, 503} {
			started := time.Now()
			c := New("", "")
			attempts, resets := 0, 0
			err := c.Attempts(context.Background(), func() error {
				attempts++
				if attempts == 1 {
					return ParseError(status, nil, "")
				}
				return nil
			}, func(modelapi.Retry) error { resets++; return nil })
			c.Close()
			if err != nil || attempts != 2 || resets != 1 || time.Since(started) != time.Second {
				t.Fatalf("status=%d attempts=%d resets=%d: %v", status, attempts, resets, err)
			}
		}
	})
}

func TestRetryCauseUnknownIsNotReplayed(t *testing.T) {
	client := New("", "")
	defer client.Close()
	calls := 0
	cause := errors.New("program invariant failed")
	err := client.Attempts(t.Context(), func() error { calls++; return cause }, nil)
	if calls != 1 || !errors.Is(err, cause) {
		t.Fatal(calls, err)
	}
}

func TestRetryCauseSurvivesCancellation(t *testing.T) {
	client := New("", "")
	defer client.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cause := errors.New("consumer commit failed")
	err := client.Attempts(ctx, func() error { cancel(); return &ConsumerError{Cause: cause} }, nil)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
