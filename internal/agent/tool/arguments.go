// Purpose: Decode and validate complete native tool argument objects against the declared parameter contract.
// Pattern: Pure parsing at the tool trust boundary.
// Usage: Runtime candidates and local execution validate the same schema before I/O.
// Related: internal/agent/tool/schema.go, internal/agent/tool/call.go, internal/tools/local/catalog/arguments.go.
package tool

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

// ArgumentError identifies a declared field that needs correction.
type ArgumentError struct {
	Name  string
	cause error
}

func (e *ArgumentError) Error() string { return e.cause.Error() }
func (e *ArgumentError) Unwrap() error { return e.cause }

// Values contains only declared fields, decoded once and owned by the caller.
type Values map[string]any

func ValidateArguments(definition Definition, body json.RawMessage) (Values, error) {
	return decodeObject(&definition, body)
}

func decodeObject(definition *Definition, body json.RawMessage) (Values, error) {
	if len(body) > MaxArgumentsBytes || !utf8.Valid(body) {
		return nil, faults.Errorf(diagcatalog.ToolInvalidOrOversizedArguments)
	}
	// A bytes.Buffer lets jsontext scan the supplied slice without growing
	// a second input buffer. Never keep a read view past the next token.
	decoder := jsontext.NewDecoder(bytes.NewBuffer(body), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	if token, err := decoder.ReadToken(); err != nil || token.Kind() != '{' {
		return nil, faults.Errorf(diagcatalog.ToolArgumentsMustBeAJSONObject)
	}
	fields := make(Values)
	for decoder.PeekKind() != '}' {
		token, err := decoder.ReadToken()
		if err != nil {
			return nil, err
		}
		if token.Kind() != '"' {
			return nil, faults.Errorf(diagcatalog.ToolInvalidArgumentKey)
		}
		key := token.String()
		if _, ok := fields[key]; ok {
			return nil, faults.Errorf(diagcatalog.ToolDuplicateArgument, key)
		}
		if definition == nil {
			if err := decoder.SkipValue(); err != nil {
				return nil, err
			}
			fields[key] = nil
			continue
		}
		i := slices.IndexFunc(definition.Parameters, func(p Parameter) bool { return p.Name == key })
		if i < 0 {
			return nil, faults.Errorf(diagcatalog.ToolUnexpectedArgument, definition.Name, key)
		}
		raw, err := decoder.ReadValue()
		if err != nil {
			return nil, err
		}
		value, err := validateValue(definition.Parameters[i], json.RawMessage(raw))
		if err != nil {
			return nil, &ArgumentError{Name: key, cause: err}
		}
		fields[key] = value
	}
	if _, err := decoder.ReadToken(); err != nil {
		return nil, err
	}
	if _, err := decoder.ReadToken(); err != io.EOF {
		return nil, faults.Errorf(diagcatalog.ToolTrailingToolArguments)
	}
	if definition == nil {
		return fields, nil
	}
	for _, p := range definition.Parameters {
		if _, ok := fields[p.Name]; !ok && p.Required {
			return nil, &ArgumentError{Name: p.Name, cause: faults.Errorf(diagcatalog.ToolMissingArgument, p.Name)}
		}
	}
	return fields, nil
}

func validateValue(p Parameter, value json.RawMessage) (any, error) {
	if string(value) == "null" {
		return nil, faults.Errorf(diagcatalog.ToolCannotBeNull, p.Name)
	}
	if p.Kind == JSONObject {
		if len(value) == 0 || value[0] != '{' || len(value) > p.MaxBytes || !jsontext.Value(value).IsValid() {
			return nil, faults.Errorf(diagcatalog.ToolInvalidOrOversizedArguments)
		}
		return json.RawMessage(bytes.Clone(value)), nil
	}
	if p.Kind == Integer {
		var number int
		if json.Unmarshal(value, &number) != nil || number < 0 || number > p.Max {
			return nil, faults.Errorf(diagcatalog.ToolRequiresAnIntegerFromTo, p.Name, p.Max)
		}
		return number, nil
	}
	if p.Kind == ObjectList {
		decoder := jsontext.NewDecoder(bytes.NewBuffer(value), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
		minimum := 1
		if p.AllowEmpty {
			minimum = 0
		}
		if v, err := decoder.ReadToken(); err != nil || v.Kind() != '[' {
			return nil, faults.Errorf(diagcatalog.ToolRequiresToObjects, p.Name, minimum, p.Max)
		}
		var items []Values
		for decoder.PeekKind() != ']' {
			raw, err := decoder.ReadValue()
			if err != nil || len(items) >= p.Max {
				return nil, faults.Errorf(diagcatalog.ToolRequiresToObjects, p.Name, minimum, p.Max)
			}
			item, err := ValidateArguments(Definition{Name: p.Name, Parameters: p.Fields}, json.RawMessage(raw))
			if err != nil {
				return nil, faults.Errorf(diagcatalog.ToolWrappedCause, p.Name, len(items), err)
			}
			items = append(items, item)
		}
		if len(items) < minimum {
			return nil, faults.Errorf(diagcatalog.ToolRequiresToObjects, p.Name, minimum, p.Max)
		}
		return items, nil
	}
	if p.Kind == TextList {
		var values []string
		if err := json.Unmarshal(value, &values); err != nil || !p.AllowEmpty && len(values) < 1 || len(values) > p.Max {
			return nil, faults.Errorf(diagcatalog.ToolRequiresABoundedStringArray, p.Name)
		}
		for _, text := range values {
			if strings.TrimSpace(text) == "" || len(text) > p.MaxBytes || strings.ContainsRune(text, 0) || !utf8.ValidString(text) {
				return nil, faults.Errorf(diagcatalog.ToolInvalidItem, p.Name)
			}
		}
		return values, nil
	}
	var text string
	if p.Kind == SingleLineText {
		// A supplementary code point can occupy two escaped UTF-16 code units.
		if len(value) > 2+12*p.Max || jsonv2.Unmarshal(value, &text) != nil || !validShortLine(text, p.Max, p.AllowEmpty) {
			return nil, faults.Errorf(diagcatalog.ToolRequiresShortLine, p.Name, p.Max)
		}
	} else {
		if err := json.Unmarshal(value, &text); err != nil || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return nil, faults.Errorf(diagcatalog.ToolRequiresAValidString, p.Name)
		}
		if len(text) > p.MaxBytes || !p.AllowEmpty && strings.TrimSpace(text) == "" {
			return nil, faults.Errorf(diagcatalog.ToolRequiresTextWithinBytes, p.Name, p.MaxBytes)
		}
	}
	if len(p.Values) > 0 && !slices.Contains(p.Values, text) {
		return nil, faults.Errorf(diagcatalog.ToolMustBeOneOf, p.Name, strings.Join(p.Values, ", "))
	}
	switch p.Kind {
	case Text, SingleLineText:
	case LiteralPath:
		if strings.ContainsAny(text, "\r\n") {
			return nil, faults.Errorf(diagcatalog.ToolRequiresOneLiteralPathWithoutLineBreaks, p.Name)
		}
	default:
		return nil, faults.Errorf(diagcatalog.ToolUnsupportedParameterKind)
	}
	return text, nil
}

func validShortLine(text string, maxCharacters int, allowEmpty bool) bool {
	visible, count := false, 0
	for _, character := range text {
		count++
		if count > maxCharacters || unicode.IsControl(character) || unicode.In(character, unicode.Zl, unicode.Zp, unicode.Bidi_Control) {
			return false
		}
		visible = visible || unicode.In(character, unicode.L, unicode.N, unicode.P, unicode.S)
	}
	return visible || allowEmpty && text == ""
}
