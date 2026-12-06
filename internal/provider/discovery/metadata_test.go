// Purpose: Verify preparation snapshots preserve retry, decoding, cancellation and ownership contracts.
// Pattern: HTTP adapter contract tests.
// Usage: go test ./internal/provider/discovery -run TestMetadata.
// Related: internal/provider/discovery/metadata.go, internal/provider/transport/metadata.go.
package discovery

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/keonho-kim/meca/internal/provider/transport"
)

func TestMetadataSnapshotRetriesAndCopies(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			fmt.Fprint(w, `{"values":"bad shape"}`)
			return
		}
		fmt.Fprint(w, `{"values":["original"]}`)
	}))
	t.Cleanup(server.Close)
	httpClient := transport.New("", "")
	t.Cleanup(httpClient.Close)
	client := Client{HTTP: httpClient}
	var first, second struct{ Values []string }
	if err := readMetadata(context.Background(), &client, server.URL, &first); err != nil {
		t.Fatal(err)
	}
	first.Values[0] = "changed"
	if err := readMetadata(context.Background(), &client, server.URL, &second); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || second.Values[0] != "original" {
		t.Fatalf("retry or ownership lost: %d %+v", calls.Load(), second)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := readMetadata(ctx, &client, server.URL, &second); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := readMetadata(context.Background(), &client, server.URL+"/fresh", &second); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatal("different endpoints shared a response")
	}
}

func TestMetadataSharesFailedPreparationOutcome(t *testing.T) {
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer endpoint.Close()
	httpClient := transport.New("", "")
	defer httpClient.Close()
	client := Client{HTTP: httpClient}
	var value map[string]any
	first := readMetadata(t.Context(), &client, endpoint.URL, &value)
	second := readMetadata(t.Context(), &client, endpoint.URL, &value)
	if first == nil || second != first || calls.Load() != 1 {
		t.Fatal("one preparation repeated its failed metadata request", calls.Load(), first, second)
	}
	fresh := Client{HTTP: httpClient}
	if err := readMetadata(t.Context(), &fresh, endpoint.URL, &value); err == nil || calls.Load() != 2 {
		t.Fatal("a new preparation reused a stale failure", calls.Load(), err)
	}
}

// metadataResponse keeps parser failures independent of real socket scheduling.
type metadataResponse string

func (body metadataResponse) RoundTrip(request *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(body))), Request: request}, nil
}

func TestMetadataTypeFailureDoesNotPoisonAnotherProjection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		httpClient := transport.New("", "")
		defer httpClient.Close()
		httpClient.HTTP.Transport = metadataResponse(`{"value":"text"}`)
		client := Client{HTTP: httpClient}
		const endpoint = "http://localhost/metadata"
		var wrong struct{ Value int }
		if err := readMetadata(t.Context(), &client, endpoint, &wrong); err == nil {
			t.Fatal("invalid shape accepted")
		}
		var right struct{ Value string }
		if err := readMetadata(t.Context(), &client, endpoint, &right); err != nil || right.Value != "text" {
			t.Fatal("one projection's type failure poisoned another", right, err)
		}
	})
}
