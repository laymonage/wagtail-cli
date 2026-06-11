package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

// roundtrip transforms a JSON literal and returns the decoded result.
func roundtrip(t *testing.T, in string) map[string]any {
	t.Helper()
	var node any
	if err := json.Unmarshal([]byte(in), &node); err != nil {
		t.Fatalf("bad input json: %v", err)
	}
	out, ok := transform(node).(map[string]any)
	if !ok {
		t.Fatalf("transform did not return an object")
	}
	return out
}

func TestNullableTypeArray(t *testing.T) {
	got := roundtrip(t, `{"type": ["string", "null"], "title": "X"}`)
	if got["type"] != "string" {
		t.Errorf("type = %v, want \"string\"", got["type"])
	}
	if got["nullable"] != true {
		t.Errorf("nullable = %v, want true", got["nullable"])
	}
}

func TestSingleElementTypeArrayCollapses(t *testing.T) {
	got := roundtrip(t, `{"type": ["integer"]}`)
	if got["type"] != "integer" {
		t.Errorf("type = %v, want \"integer\"", got["type"])
	}
	if _, has := got["nullable"]; has {
		t.Errorf("nullable should be absent for a non-null single-element array")
	}
}

func TestAnyOfNullableCollapses(t *testing.T) {
	// django-ninja renders Optional[int] as anyOf:[{integer},{null}].
	got := roundtrip(t, `{"anyOf": [{"type": "integer"}, {"type": "null"}], "title": "Id"}`)
	if got["type"] != "integer" {
		t.Errorf("type = %v, want \"integer\"", got["type"])
	}
	if got["nullable"] != true {
		t.Errorf("nullable = %v, want true", got["nullable"])
	}
	if _, has := got["anyOf"]; has {
		t.Errorf("anyOf should be removed after collapse")
	}
	if got["title"] != "Id" {
		t.Errorf("sibling keys must be preserved; title = %v", got["title"])
	}
}

func TestAnyOfMultipleNonNullLeftAlone(t *testing.T) {
	// A genuine union (integer|string, no null) must not be collapsed.
	in := `{"anyOf": [{"type": "integer"}, {"type": "string"}]}`
	got := roundtrip(t, in)
	members, ok := got["anyOf"].([]any)
	if !ok || len(members) != 2 {
		t.Fatalf("anyOf should be untouched, got %v", got["anyOf"])
	}
}

func TestNestedTransform(t *testing.T) {
	got := roundtrip(t, `{
		"components": {"schemas": {"P": {"properties": {
			"slug": {"anyOf": [{"type": "string"}, {"type": "null"}]}
		}}}}
	}`)
	slug := got["components"].(map[string]any)["schemas"].(map[string]any)["P"].(map[string]any)["properties"].(map[string]any)["slug"].(map[string]any)
	want := map[string]any{"type": "string", "nullable": true}
	if !reflect.DeepEqual(slug, want) {
		t.Errorf("nested slug = %v, want %v", slug, want)
	}
}
