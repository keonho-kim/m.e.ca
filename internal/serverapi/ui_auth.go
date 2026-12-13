//go:build !server

// Purpose: Issue bounded, expiring browser credentials without exposing the server bearer token.
// Pattern: Process-owned HTTP session adapter.
// Usage: EnableUI mounts explicit login/logout and cookie authentication.
// Related: internal/serverapi/security.go, internal/serverapi/transport.go.
package serverapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
)

const uiCookie = "meca_ui"
const uiLifetime = 8 * time.Hour

func browserCookieName(r *http.Request) string {
	identity := sha256.Sum256([]byte(strings.ToLower(r.Host)))
	return uiCookie + "_" + hex.EncodeToString(identity[:6])
}

func (t *Transport) enableUI(handler http.Handler) error {
	seed := rand.Text()
	if t.api.Remember != nil {
		if err := t.api.Remember(seed); err != nil {
			return err
		}
	}
	t.ui.seed = seed
	t.ui.handler = handler
	t.ui.sessions = &browserSessions{values: make(map[[32]byte]*browserSession)}
	mux := t.handler.(*http.ServeMux)
	mux.HandleFunc("GET /ui/mcp-frame", mcpFrame)
	mux.Handle("GET /ui/", handler)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/ui/", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("POST /v1/ui/login", t.uiLogin)
	mux.HandleFunc("POST /v1/ui/pick-folder", t.pickFolder)
	mux.HandleFunc("POST /v1/ui/logout", t.uiLogout)
	mux.HandleFunc("GET /v1/ui/session", t.uiSession)
	mux.HandleFunc("GET /v1/ui/events", t.uiObserver)
	mux.HandleFunc("POST /v1/ui/thumbnail", t.uiThumbnail)
	return nil
}

func (t *Transport) uiSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	buildID := ""
	if build, ok := t.ui.handler.(interface{ BuildID() string }); ok {
		buildID = build.BuildID()
	}
	_ = json.NewEncoder(w).Encode(struct {
		Authenticated bool   `json:"authenticated"`
		BuildID       string `json:"buildId,omitempty"`
	}{Authenticated: t.browserAuthenticated(r), BuildID: buildID})
}

func (t *Transport) uiLogin(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !t.authenticates(token) {
		http.Error(w, diag.Text(diag.UIAuthRejected), http.StatusUnauthorized)
		return
	}
	now := time.Now()
	// One process-lived masking prefix avoids expanding secret history and
	// invalidating document revisions on every login; each session is still random.
	value := t.ui.seed + "." + rand.Text()
	t.ui.sessions.mu.Lock()
	for key, session := range t.ui.sessions.values {
		if !session.expiry.After(now) {
			t.ui.sessions.revokeLocked(key)
		}
	}
	if old, err := r.Cookie(browserCookieName(r)); err == nil {
		t.ui.sessions.revokeLocked(sha256.Sum256([]byte(old.Value)))
	}
	if len(t.ui.sessions.values) >= 64 {
		t.ui.sessions.mu.Unlock()
		http.Error(w, diag.Text(diag.UIAuthCapacity), http.StatusTooManyRequests)
		return
	}
	t.ui.sessions.values[sha256.Sum256([]byte(value))] = newBrowserSession(t.ctx, now.Add(uiLifetime))
	t.ui.sessions.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: browserCookieName(r), Value: value, Path: "/v1", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: int(uiLifetime.Seconds())})
	w.WriteHeader(http.StatusNoContent)
}

func (t *Transport) uiLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(browserCookieName(r)); err == nil {
		t.ui.sessions.mu.Lock()
		t.ui.sessions.revokeLocked(sha256.Sum256([]byte(cookie.Value)))
		t.ui.sessions.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: browserCookieName(r), Path: "/v1", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}
