//go:build !server

// Purpose: Isolate user-opened MCP App HTML from the authenticated workspace.
// Pattern: Static opaque-origin sandbox bootstrap.
// Usage: The embedded settings viewer supplies one document through its parent window.
// Related: internal/serverapi/ui_auth.go, webui/src/pages/workspace/ui/settings/mcp-app.tsx.
package serverapi

import (
	"io"
	"net/http"
)

func mcpFrame(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Sec-Fetch-Dest") != "iframe" {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), clipboard-read=(), clipboard-write=()")
	h.Set("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; frame-ancestors 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; form-action 'none'; base-uri 'none'")
	_, _ = io.WriteString(w, `<!doctype html><script>
 addEventListener('message', function load(event) {
 if (event.source !== parent || event.origin !== location.origin || typeof event.data?.mecaDocument !== 'string') return;
 removeEventListener('message',load);
 document.open();
 document.write(event.data.mecaDocument);
 document.close();
 });
 </script>`)
}
