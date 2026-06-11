// Package schema parses the per-type schema returned by GET /schema/{type}/ and uses
// it to turn CLI --field/--title flags into a JSON request body for create/update.
//
// The parser is deliberately tolerant: the schema endpoint is not described in the
// OpenAPI doc and may evolve, so anything we don't recognise degrades to "pass the
// value through as a string" rather than failing. The server is the authority; the
// CLI must never be stricter than it.
//
// Scope is primitives-first: string/integer/number/boolean (and date-formatted
// strings) are coerced from --field values. Composite fields (StreamField bodies,
// relationship arrays — JSON Schema type "array"/"object") are recognised but not yet
// authorable from the CLI; callers are warned rather than silently sending bad data.
package schema

import (
	"encoding/json"
	"fmt"
)

// Kind is the resolved primitive category of a field.
type Kind int

const (
	KindUnknown Kind = iota
	KindString
	KindInteger
	KindNumber
	KindBoolean
	KindComposite // array/object — StreamField, relationships, etc. (deferred)
)

// Field is the resolved, CLI-relevant description of one create/patch property.
type Field struct {
	Name     string
	Kind     Kind
	Required bool
	Format   string // e.g. "date" for date-formatted strings
}

// TypeSchema is the parsed view of a single page type's schema document.
type TypeSchema struct {
	Type   string
	Fields map[string]Field
	// order preserves declaration order for stable messages.
	order []string
}

// rawSchema mirrors the parts of the schema document we read. Everything is optional;
// missing pieces simply yield an empty schema (and lenient downstream behaviour).
type rawSchema struct {
	Type         string            `json:"type"`
	CreateSchema *jsonSchemaObject `json:"create_schema"`
	PatchSchema  *jsonSchemaObject `json:"patch_schema"`
}

type jsonSchemaObject struct {
	Properties map[string]jsonSchemaProp `json:"properties"`
	Required   []string                  `json:"required"`
}

type jsonSchemaProp struct {
	Type   string           `json:"type"`
	Format string           `json:"format"`
	AnyOf  []jsonSchemaProp `json:"anyOf"`
	Ref    string           `json:"$ref"`
	Items  json.RawMessage  `json:"items"`
}

// Operation selects which sub-schema to parse.
type Operation int

const (
	// Create parses create_schema (used by `pages create`).
	Create Operation = iota
	// Patch parses patch_schema (used by `pages update`).
	Patch
)

// Parse reads a raw GET /schema/{type}/ response and returns the parsed schema for the
// given operation. A nil/missing sub-schema yields an empty (but non-nil) TypeSchema,
// so callers can proceed in pass-through mode.
func Parse(raw json.RawMessage, op Operation) (*TypeSchema, error) {
	var rs rawSchema
	if err := json.Unmarshal(raw, &rs); err != nil {
		return nil, fmt.Errorf("parsing type schema: %w", err)
	}
	obj := rs.CreateSchema
	if op == Patch {
		obj = rs.PatchSchema
	}
	ts := &TypeSchema{Type: rs.Type, Fields: map[string]Field{}}
	if obj == nil {
		return ts, nil
	}
	requiredSet := map[string]bool{}
	for _, r := range obj.Required {
		requiredSet[r] = true
	}
	for name, prop := range obj.Properties {
		kind, format := resolveKind(prop)
		ts.Fields[name] = Field{
			Name:     name,
			Kind:     kind,
			Required: requiredSet[name],
			Format:   format,
		}
		ts.order = append(ts.order, name)
	}
	return ts, nil
}

// resolveKind reduces a property (possibly an anyOf with a null member) to a single
// primitive Kind and an optional format string.
func resolveKind(p jsonSchemaProp) (Kind, string) {
	// Unwrap anyOf: take the first non-null member (django-ninja's Optional[...] shape).
	if len(p.AnyOf) > 0 {
		for _, m := range p.AnyOf {
			if m.Type == "null" {
				continue
			}
			return resolveKind(m)
		}
	}
	if p.Ref != "" {
		return KindComposite, ""
	}
	switch p.Type {
	case "string":
		return KindString, p.Format
	case "integer":
		return KindInteger, ""
	case "number":
		return KindNumber, ""
	case "boolean":
		return KindBoolean, ""
	case "array", "object":
		return KindComposite, ""
	default:
		return KindUnknown, ""
	}
}

// Field returns the parsed field by name and whether it is known to the schema.
func (ts *TypeSchema) Field(name string) (Field, bool) {
	f, ok := ts.Fields[name]
	return f, ok
}

// RequiredUserFields returns the names of required fields that the user must supply via
// --field/--title, excluding fields the CLI sets implicitly (type, parent). Order is
// stable for predictable error messages.
func (ts *TypeSchema) RequiredUserFields() []string {
	implicit := map[string]bool{"type": true, "parent": true}
	var out []string
	for _, name := range ts.order {
		if implicit[name] {
			continue
		}
		if ts.Fields[name].Required {
			out = append(out, name)
		}
	}
	return out
}
