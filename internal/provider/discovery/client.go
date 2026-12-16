// Purpose: Bind one serial metadata preparation and its last GET outcome to a caller-owned transport.
// Pattern: Metadata adapter.
// Usage: Model setup borrows the transport from its HTTP client.
// Related: internal/provider/discovery/discovery.go, internal/provider/transport/client.go.
package discovery

import (
	"encoding/json"

	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/provider/transport"
)

type Client struct {
	router         *routerCatalog
	routerErr      error
	imageModel     string
	imageInput     connection.ImageInput
	ollamaName     string
	ollamaSnapshot *ollamaModel
	Connection     connection.Connection
	HTTP           *transport.Client
	lastEndpoint   string
	lastResponse   json.RawMessage
	lastError      error
}

func (c *Client) url(path string) string { return c.Connection.APIBase() + "/" + path }
