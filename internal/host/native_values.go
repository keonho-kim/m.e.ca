// Purpose: Preserve 64-bit provenance and usage values through JavaScript JSON decoding.
// Pattern: Wire values using decimal strings for int64 fields.
// Usage: Lossless model/message/result codecs use these values at the host boundary.
// Related: internal/host/codec.go, internal/agent/team/source/public.go.
package host

import (
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/team/source"
)

type NativeSource struct {
	Session  string
	Sequence int64 `json:",string"`
	Author   string
	Kind     string
}

func EncodeSource(v *source.Public) *NativeSource {
	if v == nil {
		return nil
	}
	return &NativeSource{v.Session, v.Sequence, v.Author, v.Kind}
}
func (v *NativeSource) native() *source.Public {
	if v == nil {
		return nil
	}
	return &source.Public{Session: v.Session, Sequence: v.Sequence, Author: v.Author, Kind: v.Kind}
}

type NativeUsage struct {
	Input  int64 `json:",string"`
	Output int64 `json:",string"`
	Cost   *float64
}

func (v *NativeUsage) native() *model.TokenUsage {
	if v == nil {
		return nil
	}
	return &model.TokenUsage{Input: v.Input, Output: v.Output, Cost: v.Cost}
}
