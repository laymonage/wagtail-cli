package schema

import (
	"fmt"
	"strconv"
	"strings"
)

// BuildResult is the outcome of mapping CLI flags onto a request body.
type BuildResult struct {
	// Body is the JSON object to send (field name -> coerced value).
	Body map[string]any
	// Warnings are non-fatal advisories (unknown field, composite field passed as
	// string, etc.) intended for stderr.
	Warnings []string
}

// BuildInput carries the user-supplied flags for a create/update.
type BuildInput struct {
	Title  string   // --title (empty if unset; required by create)
	Fields []string // repeated --field "key:value"
}

// Build maps the input flags onto a request body using the parsed schema for coercion
// and validation. It is lenient: unknown or composite fields produce warnings, not
// errors, and unparsed-but-known primitives still go through. The only hard errors are
// malformed --field syntax and (for create) missing required fields.
//
// op controls required-field enforcement: Create requires the schema's required user
// fields to be present; Patch sends only what was supplied.
func (ts *TypeSchema) Build(in BuildInput, op Operation) (*BuildResult, error) {
	res := &BuildResult{Body: map[string]any{}}

	if in.Title != "" {
		res.Body["title"] = in.Title
	}

	for _, raw := range in.Fields {
		key, val, err := splitField(raw)
		if err != nil {
			return nil, err
		}
		field, known := ts.Field(key)
		if !known {
			res.Warnings = append(res.Warnings,
				fmt.Sprintf("field %q is not in the schema for %s; sending as a string", key, ts.Type))
			res.Body[key] = val
			continue
		}
		coerced, warn := coerce(field, val)
		if warn != "" {
			res.Warnings = append(res.Warnings, warn)
		}
		res.Body[key] = coerced
	}

	if op == Create {
		if err := ts.checkRequired(res.Body); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// checkRequired returns an error listing any required user-fields absent from body.
// "title" counts whether it came from --title or --field.
func (ts *TypeSchema) checkRequired(body map[string]any) error {
	var missing []string
	for _, name := range ts.RequiredUserFields() {
		if _, ok := body[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required field(s) for %s: %s", ts.Type, strings.Join(missing, ", "))
	}
	return nil
}

// splitField parses "key:value" on the first colon. The value may contain colons.
func splitField(raw string) (key, val string, err error) {
	idx := strings.IndexByte(raw, ':')
	if idx < 0 {
		return "", "", fmt.Errorf("invalid --field %q: expected key:value", raw)
	}
	key = strings.TrimSpace(raw[:idx])
	if key == "" {
		return "", "", fmt.Errorf("invalid --field %q: empty key", raw)
	}
	return key, raw[idx+1:], nil
}

// coerce converts a string value to the field's primitive type. On a parse failure for
// a numeric/boolean field it returns the original string plus a warning, leaving the
// server to have the final say (lenient by design). Composite fields are passed through
// as strings with a warning that CLI authoring of them isn't supported yet.
func coerce(f Field, val string) (any, string) {
	switch f.Kind {
	case KindInteger:
		n, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return val, fmt.Sprintf("field %q expects an integer; sending %q as-is", f.Name, val)
		}
		return n, ""
	case KindNumber:
		n, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return val, fmt.Sprintf("field %q expects a number; sending %q as-is", f.Name, val)
		}
		return n, ""
	case KindBoolean:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return val, fmt.Sprintf("field %q expects a boolean (true/false); sending %q as-is", f.Name, val)
		}
		return b, ""
	case KindComposite:
		return val, fmt.Sprintf("field %q is a composite (StreamField/relation); CLI authoring isn't supported yet, sending %q as a string", f.Name, val)
	default:
		// KindString, KindUnknown, date-formatted strings: send verbatim.
		return val, ""
	}
}
