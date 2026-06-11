// Command downconvert rewrites the OpenAPI 3.1 constructs that oapi-codegen cannot
// yet handle into their 3.0 equivalents, in-place across the whole document:
//
//   - type: ["string", "null"]              ->  type: "string", nullable: true
//   - type: ["string"]                      ->  type: "string"  (collapse singletons)
//   - anyOf/oneOf: [{type:X}, {type:null}]  ->  the X schema with nullable: true
//
// and lowers the top-level "openapi" version to 3.0.x. Wagtail's API v3 schema
// only uses these constructs, so this targeted transform is sufficient; it is not a
// general-purpose 3.1->3.0 converter. Run via `go generate ./...` (see tools/gen.go).
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: downconvert <in.json> <out.json>")
		os.Exit(2)
	}
	in, err := os.ReadFile(os.Args[1])
	if err != nil {
		fatal(err)
	}
	var doc any
	if err := json.Unmarshal(in, &doc); err != nil {
		fatal(err)
	}
	doc = transform(doc)
	if m, ok := doc.(map[string]any); ok {
		if _, has := m["openapi"]; has {
			m["openapi"] = "3.0.3"
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(os.Args[2], append(out, '\n'), 0o644); err != nil {
		fatal(err)
	}
}

// transform walks the decoded JSON and rewrites nullable type arrays. It returns
// the (possibly replaced) node so callers can reassign in place.
func transform(node any) any {
	switch v := node.(type) {
	case map[string]any:
		if t, ok := v["type"].([]any); ok {
			v["type"] = lowerTypeArray(t, v)
		}
		// Collapse `anyOf`/`oneOf` whose only members are a single concrete schema
		// plus a {type:"null"} into that schema with nullable:true. This is how
		// django-ninja renders Optional[...] in 3.1.
		for _, kw := range []string{"anyOf", "oneOf"} {
			if members, ok := v[kw].([]any); ok {
				if collapsed := collapseNullable(members, v, kw); collapsed {
					break
				}
			}
		}
		for key, child := range v {
			v[key] = transform(child)
		}
		return v
	case []any:
		for i, child := range v {
			v[i] = transform(child)
		}
		return v
	default:
		return node
	}
}

// lowerTypeArray converts a 3.1 type array into a 3.0 scalar type. A "null" member
// becomes `nullable: true` on the enclosing schema object; the remaining single type
// is returned as a string. Arrays that don't reduce to one non-null type are left
// as-is (the caller stores whatever we return).
func lowerTypeArray(types []any, schema map[string]any) any {
	var nonNull []any
	for _, t := range types {
		if s, ok := t.(string); ok && s == "null" {
			schema["nullable"] = true
			continue
		}
		nonNull = append(nonNull, t)
	}
	if len(nonNull) == 1 {
		return nonNull[0]
	}
	return nonNull
}

// collapseNullable rewrites `schema[kw]` (an anyOf/oneOf member list) in place when
// it consists of exactly one non-null schema and one or more {type:"null"} members.
// The lone non-null member's keys are merged onto the enclosing schema and the
// keyword is removed, with nullable:true added. Returns true if it collapsed.
func collapseNullable(members []any, schema map[string]any, kw string) bool {
	var nonNull []map[string]any
	sawNull := false
	for _, m := range members {
		obj, ok := m.(map[string]any)
		if !ok {
			return false // non-object member; leave the construct untouched
		}
		if obj["type"] == "null" {
			sawNull = true
			continue
		}
		nonNull = append(nonNull, obj)
	}
	if !sawNull || len(nonNull) != 1 {
		return false
	}
	delete(schema, kw)
	for k, val := range nonNull[0] {
		schema[k] = val
	}
	schema["nullable"] = true
	return true
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "downconvert:", err)
	os.Exit(1)
}
