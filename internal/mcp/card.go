// Purpose: Retrieve a bounded public Server Card at a registered HTTP endpoint.
// Pattern: Same-endpoint discovery adapter.
// Usage: The settings inspector requests a card without starting a session.
// Related: internal/mcp/runtime.go.
package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

func card(ctx context.Context, e entry) (any, error) {
	if e.Transport != "http" {
		return nil, invalid("HTTP server required")
	}
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(e.Target, "/")+"/server-card", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/mcp-server-card+json")
	t := newHTTPTransport()
	defer t.CloseIdleConnections()
	client := http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, failed(ctx, "card")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 262145))
	if err != nil || resp.StatusCode != 200 || len(data) > 262144 || !json.Valid(data) {
		return nil, failed(ctx, "card")
	}
	return json.RawMessage(data), nil
}
