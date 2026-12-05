// Purpose: Independently compare rendered JSON tokens without decoding containers or numeric values.
// Pattern: Streaming equivalence guard.
// Usage: Encode verifies its output; evaluation also compares canonical fixture values.
// Related: internal/agent/context/representation/encode.go, scripts/contexteval/main.go.
package representation

import (
	"encoding/json/jsontext"
	"io"
	"strings"
)

// Equivalent compares one complete JSON value, preserving types, numeric
// spelling and field/element order while decoding equivalent string escapes.
// Duplicate occurrences remain ordered tokens; Encode checks uniqueness once.
func Equivalent(a, b string) bool {
	if len(a) > maxBytes || len(b) > maxBytes {
		return false
	}
	x := jsontext.NewDecoder(strings.NewReader(a), jsontext.AllowDuplicateNames(true))
	y := jsontext.NewDecoder(strings.NewReader(b), jsontext.AllowDuplicateNames(true))
	for tokens := 0; tokens < 3*maxNodes; tokens++ {
		left, xe := x.ReadToken()
		right, ye := y.ReadToken()
		if xe != nil || ye != nil || left.Kind() != right.Kind() || left.String() != right.String() || x.StackDepth() > maxDepth || y.StackDepth() > maxDepth {
			return false
		}
		if x.StackDepth() == 0 && y.StackDepth() == 0 {
			_, xe = x.ReadToken()
			_, ye = y.ReadToken()
			return xe == io.EOF && ye == io.EOF
		}
	}
	return false
}
