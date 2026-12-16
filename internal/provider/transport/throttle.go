// Purpose: Coordinate provider cooldowns across requests sharing the same endpoint and identity.
// Pattern: Bounded registry of temporary rate limits.
// Usage: SendOnce records overload and checks admission before starting its idle timer.
// Related: internal/provider/transport/transport.go, internal/provider/transport/retry.go.
package transport

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type cooldown struct {
	until time.Time
	pace  *rate.Limiter
}

var overloads = struct {
	sync.Mutex
	entries map[[32]byte]cooldown
}{entries: make(map[[32]byte]cooldown)}

func (c *Client) throttleKey(req *http.Request) [32]byte {
	return sha256.Sum256([]byte(req.URL.Scheme + "://" + req.URL.Host + "\x00" + c.key))
}

func (c *Client) throttle(req *http.Request, err error) {
	var failure *responseError
	if !errors.As(err, &failure) || failure.retryAfter <= 0 {
		return
	}
	id := c.throttleKey(req)
	now := time.Now()
	until := now.Add(failure.retryAfter)
	overloads.Lock()
	defer overloads.Unlock()
	for k, v := range overloads.entries {
		if now.After(v.until.Add(time.Second)) {
			delete(overloads.entries, k)
		}
	}
	old, ok := overloads.entries[id]
	if (!ok && len(overloads.entries) >= 128) || !old.until.Before(until) {
		return
	}
	overloads.entries[id] = cooldown{until, rate.NewLimiter(rate.Every(100*time.Millisecond), 1)}
}

func (c *Client) waitForProvider(req *http.Request) error {
	ctx := req.Context()
	overloads.Lock()
	if len(overloads.entries) == 0 {
		overloads.Unlock()
		return nil
	}
	id := c.throttleKey(req)
	for {
		entry, ok := overloads.entries[id]
		if !ok || time.Since(entry.until) > time.Second {
			delete(overloads.entries, id)
			overloads.Unlock()
			return nil
		}
		overloads.Unlock()
		wait := time.Until(entry.until)
		if wait > 5*time.Minute {
			return &PermanentError{Cause: fault.Errorf(diag.ProviderCooldown)}
		}
		if wait <= 0 {
			if err := entry.pace.Wait(ctx); err != nil {
				return err
			}
			overloads.Lock()
			if overloads.entries[id].pace == entry.pace {
				overloads.Unlock()
				return nil
			}
			continue
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		overloads.Lock()
	}
}
