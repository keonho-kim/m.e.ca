// Purpose: Own read-only document rendering within the browser tool session.
// Pattern: Browser lifecycle adapter over the read-only document transport.
// Usage: The local executor prepares and runs web_fetch through this Session.
// Related: internal/tools/browser/session.go, internal/tools/browser/chromium/render.go.
package browser

import (
	"context"
	"strings"
	"time"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/tools/browser/chromium"
	"github.com/keonho-kim/meca/internal/tools/browser/runtime"
	"github.com/keonho-kim/meca/internal/tools/browser/webfetch"
)

func (s *Session) PrepareDocument(input webfetch.Input) (webfetch.Request, error) {
	request, err := s.documents.Prepare(input)
	if err != nil {
		return webfetch.Request{}, err
	}
	if request.StartsDocument() && !runtime.ChromeAvailable(s.state) {
		return webfetch.Request{}, fault.New(diag.FailedPrecondition, diag.WebFetchBrowser)
	}
	return request, nil
}

func (s *Session) ReadDocument(ctx context.Context, request webfetch.Request) (webfetch.Page, error) {
	if s.documents == nil {
		return webfetch.Page{}, fault.New(diag.FailedPrecondition, diag.WebFetchDisabled)
	}
	select {
	case s.gate <- struct{}{}:
		defer func() { <-s.gate }()
	case <-ctx.Done():
		return webfetch.Page{}, ctx.Err()
	}
	if request.StartsDocument() && !runtime.ChromeAvailable(s.state) {
		return webfetch.Page{}, fault.New(diag.FailedPrecondition, diag.WebFetchBrowser)
	}
	var next documentView
	mask := s.maskVersion()
	page, err := s.documents.Read(ctx, request, func(ctx context.Context, address string, main chromium.Response, load chromium.LoadResource) (string, error) {
		next.address = address
		return s.engine.render(ctx, s.state, address, main, load, &next.text)
	})
	if request.StartsDocument() {
		s.recent = documentView{}
		if err == nil && next.text != "" && next.address == page.URL && !strings.ContainsAny(next.address, "?#") && mask == s.maskVersion() {
			next.text = s.redact(next.text)
			next.mask = mask
			next.until = time.Now().Add(30 * time.Second)
			if len(next.text) <= 16384 {
				s.recent = next
			}
		}
	}
	return page, err
}
