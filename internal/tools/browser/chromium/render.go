// Purpose: Render one requested main document and capture its live HTML with a hard lifetime.
// Pattern: Isolated browser context per document in a private Chromium process.
// Usage: WebFetch supplies pre-validated document bytes and a bounded resource loader.
// Related: internal/tools/browser/chromium/resources.go, internal/tools/browser/webfetch/document.go.
package chromium

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/tools/browser/telemetry"
)

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// LoadResource is the sole network-capable component of the document controller.
type LoadResource func(ctx context.Context, address, method string, maxBytes int) (Response, error)
type Render func(context.Context, string, Response, LoadResource) (string, error)

const maximumHTML = 2 << 20

// Renderer owns an isolated, network-denied Chromium. The engine serializes
// access. A cancelled or failed render retires the whole renderer.
type Renderer struct {
	browser      *pipe
	cancel       context.CancelFunc
	closeBrowser func() error
}

func Open(executable, base string) (*Renderer, error) {
	lifetime, cancel := context.WithCancel(context.Background())
	browser, closeBrowser, err := start(lifetime, executable, base)
	if err != nil {
		cancel()
		return nil, err
	}
	return &Renderer{browser, cancel, closeBrowser}, nil
}
func (r *Renderer) Close() error { r.cancel(); return r.closeBrowser() }

func (r *Renderer) Render(ctx context.Context, address string, main Response, load LoadResource, visible *string) (html string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	memory := processmemory.NewPayloadLease()
	defer memory.Close()
	if err := memory.Resize(4 * maxFrame); err != nil {
		return "", err
	}
	stop := context.AfterFunc(ctx, r.cancel)
	defer func() {
		if !stop() {
			err = ctx.Err()
		}
	}()
	var isolated struct{ BrowserContextID string }
	if err := r.browser.call("", "Target.createBrowserContext", map[string]bool{"disposeOnDetach": true}, &isolated, nil); err != nil {
		return "", err
	}
	if isolated.BrowserContextID == "" {
		return "", fault.Errorf(diag.WebFetchNavigation)
	}
	p := page{browser: r.browser, address: address, main: main, load: load}
	html, err = p.render(isolated.BrowserContextID)
	if err != nil {
		return "", err
	}
	if visible != nil && len(html) <= 64<<10 {
		*visible = p.visibleText()
	}
	telemetry.Observe(ctx, r.browser.pid, "web_fetch")
	err = r.browser.call("", "Target.disposeBrowserContext", map[string]string{"browserContextId": isolated.BrowserContextID}, nil, nil)
	return html, err
}

type page struct {
	browser                         *pipe
	address, session, frame, loaded string
	main                            Response
	load                            LoadResource
	served                          bool
	requests, bytes                 int
}

func (p *page) render(contextID string) (string, error) {
	if err := p.browser.call("", "Browser.setDownloadBehavior", map[string]string{"behavior": "deny", "browserContextId": contextID}, nil, nil); err != nil {
		return "", err
	}
	var target struct{ TargetID string }
	if err := p.browser.call("", "Target.createTarget", map[string]string{"url": "about:blank", "browserContextId": contextID}, &target, nil); err != nil {
		return "", err
	}
	var attached struct{ SessionID string }
	if err := p.browser.call("", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached, nil); err != nil {
		return "", err
	}
	p.session = attached.SessionID
	for _, command := range []struct {
		method string
		params any
	}{
		{"Page.enable", nil},
		{"Page.setLifecycleEventsEnabled", map[string]any{"enabled": true}},
		{"Network.setBypassServiceWorker", map[string]any{"bypass": true}},
		{"Network.setCacheDisabled", map[string]any{"cacheDisabled": true}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": restrictDocumentWindow}},
		{"Fetch.enable", map[string]any{"patterns": []map[string]string{{"urlPattern": "*", "requestStage": "Request"}}}},
	} {
		if err := p.call(command.method, command.params, nil); err != nil {
			return "", err
		}
	}
	var tree struct {
		FrameTree struct{ Frame struct{ ID string } }
	}
	if err := p.call("Page.getFrameTree", nil, &tree); err != nil {
		return "", err
	}
	p.frame = tree.FrameTree.Frame.ID
	var navigation struct{ LoaderID, ErrorText string }
	if err := p.call("Page.navigate", map[string]any{"url": p.address}, &navigation); err != nil {
		return "", err
	}
	if navigation.ErrorText != "" || navigation.LoaderID == "" {
		return "", fault.Errorf(diag.WebFetchNavigation)
	}
	if err := p.waitForDocument(navigation.LoaderID); err != nil {
		return "", err
	}
	if !p.served {
		return "", fault.Errorf(diag.WebFetchNavigation)
	}
	var root struct{ Root struct{ NodeID int } }
	if err := p.call("DOM.getDocument", map[string]any{"depth": 0}, &root); err != nil {
		return "", err
	}
	var content struct{ OuterHTML string }
	if err := p.call("DOM.getOuterHTML", map[string]any{"nodeId": root.Root.NodeID}, &content); err != nil {
		return "", err
	}
	if len(content.OuterHTML) > maximumHTML {
		return "", fault.New(diag.ResourceExhausted, diag.WebFetchBodyLimit)
	}
	return content.OuterHTML, nil
}

// Disable peer transport and new-window entry points before document scripts run.
const restrictDocumentWindow = `for (const name of ["RTCPeerConnection", "webkitRTCPeerConnection"]) {
  Object.defineProperty(globalThis, name, { value: undefined, writable: false, configurable: false });
}
Object.defineProperty(globalThis, "open", { value: () => null, writable: false, configurable: false });`

func (p *page) call(method string, params, result any) error {
	return p.browser.call(p.session, method, params, result, p.event)
}

func (p *page) event(frame message) error {
	if frame.SessionID != p.session {
		return nil
	}
	switch frame.Method {
	case "Fetch.requestPaused":
		return p.resource(frame.Params)
	case "Page.frameNavigated":
		var event struct {
			Frame struct{ ID, URL, UnreachableURL string }
		}
		if err := json.Unmarshal(frame.Params, &event); err != nil {
			return err
		}
		if p.served && event.Frame.ID == p.frame && (event.Frame.UnreachableURL != "" || !sameURL(event.Frame.URL, p.address)) {
			return fault.Errorf(diag.WebFetchNavigation)
		}
	case "Page.lifecycleEvent":
		var event struct{ FrameID, LoaderID, Name string }
		if err := json.Unmarshal(frame.Params, &event); err != nil {
			return err
		}
		if event.FrameID == p.frame && event.Name == "load" {
			p.loaded = event.LoaderID
		}
	}
	return nil
}

func (p *page) waitForDocument(loader string) error {
	var quiet *time.Timer
	defer func() {
		if quiet != nil {
			quiet.Stop()
		}
	}()
	var quietTime <-chan time.Time
	const renderQuiet = 250 * time.Millisecond
	for {
		if p.loaded == loader && quiet == nil {
			quiet = time.NewTimer(renderQuiet)
			quietTime = quiet.C
		}
		select {
		case <-p.browser.ctx.Done():
			return p.browser.ctx.Err()
		case <-quietTime:
			return nil
		case item, ok := <-p.browser.messages:
			frame, err := p.browser.result(item, ok)
			if err != nil {
				return err
			}
			requests := p.requests
			if err := p.event(frame); err != nil {
				return err
			}
			if quiet != nil && requests != p.requests {
				quiet.Reset(renderQuiet)
			}
		}
	}
}

// Capture a bounded rendered body, not the Markdown projection. An isolated
// world avoids page-defined getters. If unavailable, interactive open stays live.
func (p *page) visibleText() string {
	var world struct{ ExecutionContextID int }
	if err := p.call("Page.createIsolatedWorld", map[string]string{"frameId": p.frame, "worldName": "meca-reader"}, &world); err != nil || world.ExecutionContextID == 0 {
		return ""
	}
	var response struct{ Result struct{ Value string } }
	params := map[string]any{"contextId": world.ExecutionContextID, "returnByValue": true, "expression": `(() => { const s=document.body?.innerText; return s && s.length<=16384 ? s : ""; })()`}
	if err := p.call("Runtime.evaluate", params, &response); err != nil || len(response.Result.Value) > 16384 {
		return ""
	}
	return response.Result.Value
}
