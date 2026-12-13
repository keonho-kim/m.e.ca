// Purpose: Deliver server input requests to the workspace owner without involving model context.
// Pattern: Bounded request and response rendezvous.
// Usage: OAuth and elicitation handlers wait for an authenticated response or cancellation.
// Related: internal/mcp/client.go, internal/mcp/runtime.go.
package mcp

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/auth"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type question struct {
	ID      string          `json:"id"`
	Server  string          `json:"server"`
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	answer  chan answer
}

type answer struct {
	ID      string          `json:"id"`
	Action  string          `json:"action"`
	Content json.RawMessage `json:"content"`
}

func (r *Runtime) ask(ctx context.Context, e entry, kind string, value any) (answer, error) {
	if r.NonInteractive {
		return answer{Action: "decline"}, nil
	}
	data, err := json.Marshal(value)
	if err != nil || len(data) > 32<<10 {
		return answer{}, budget()
	}
	q := question{rand.Text(), e.Name, kind, data, make(chan answer, 1)}
	r.mu.Lock()
	if r.closed || len(r.pending) >= 8 {
		r.mu.Unlock()
		return answer{}, budget()
	}
	if r.pending == nil {
		r.pending = make(map[string]question)
	}
	r.pending[q.ID] = q
	r.mu.Unlock()
	if r.NotifyInput != nil {
		r.NotifyInput()
	}
	defer func() {
		r.mu.Lock()
		delete(r.pending, q.ID)
		r.mu.Unlock()
		if r.NotifyInput != nil {
			r.NotifyInput()
		}
	}()
	select {
	case <-ctx.Done():
		return answer{}, ctx.Err()
	case reply := <-q.answer:
		return reply, nil
	}
}

func (r *Runtime) interact(req Request) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if req.Action == "pending" {
		out := make([]question, 0, len(r.pending))
		for _, q := range r.pending {
			out = append(out, q)
		}
		return out, nil
	}
	var a answer
	if len(req.Params) > 64<<10 || json.Unmarshal(req.Params, &a) != nil || a.Action != "accept" && a.Action != "decline" && a.Action != "cancel" {
		return nil, invalid("input response")
	}
	q, ok := r.pending[a.ID]
	if !ok {
		return nil, stale()
	}
	delete(r.pending, a.ID)
	q.answer <- a
	return true, nil
}

func (r *Runtime) elicit(ctx context.Context, e entry, p *sdk.ElicitParams) (*sdk.ElicitResult, error) {
	if p.URL != "" {
		u, err := url.Parse(p.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return nil, invalid("elicitation URL")
		}
	}
	a, err := r.ask(ctx, e, "elicitation", p)
	if err != nil {
		return nil, err
	}
	result := &sdk.ElicitResult{Action: a.Action}
	if a.Action == "accept" && p.URL == "" && json.Unmarshal(a.Content, &result.Content) != nil {
		return nil, invalid("form response")
	}
	return result, nil
}

func (r *Runtime) codeFetcher(e entry, redirect string) auth.AuthorizationCodeFetcher {
	return func(ctx context.Context, p *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
		if !strings.HasPrefix(p.URL, "https://") {
			return nil, invalid("OAuth endpoint")
		}
		a, err := r.ask(ctx, e, "oauth", map[string]string{"url": p.URL, "redirect": redirect})
		if err != nil {
			return nil, err
		}
		var target string
		if a.Action != "accept" || json.Unmarshal(a.Content, &target) != nil {
			return nil, invalid("OAuth response")
		}
		u, err := url.Parse(target)
		if err != nil || u.Fragment != "" || strings.SplitN(target, "?", 2)[0] != redirect || u.Query().Get("code") == "" {
			return nil, invalid("OAuth redirect")
		}
		q := u.Query()
		return &auth.AuthorizationResult{Code: q.Get("code"), State: q.Get("state"), Iss: q.Get("iss")}, nil
	}
}
