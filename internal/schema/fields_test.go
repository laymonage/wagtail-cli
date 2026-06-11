package schema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func loadBlogSchema(t *testing.T) *TypeSchema {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "schema_blogpage.json"))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	ts, err := Parse(json.RawMessage(b), Create)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return ts
}

func TestParseResolvesKinds(t *testing.T) {
	ts := loadBlogSchema(t)
	cases := map[string]Kind{
		"title":                    KindString,    // plain string
		"introduction":             KindString,    // anyOf string|null
		"image":                    KindInteger,   // anyOf integer|null
		"date_published":           KindString,    // anyOf {string,format:date}|null
		"body":                     KindComposite, // anyOf array|null (StreamField)
		"blog_person_relationship": KindComposite, // array of $ref
	}
	for name, want := range cases {
		f, ok := ts.Field(name)
		if !ok {
			t.Errorf("field %q not found in parsed schema", name)
			continue
		}
		if f.Kind != want {
			t.Errorf("field %q kind = %d, want %d", name, f.Kind, want)
		}
	}
	if f, _ := ts.Field("date_published"); f.Format != "date" {
		t.Errorf("date_published format = %q, want \"date\"", f.Format)
	}
}

func TestRequiredUserFieldsExcludesImplicit(t *testing.T) {
	ts := loadBlogSchema(t)
	got := ts.RequiredUserFields()
	// required is [type, parent, title]; type/parent are implicit, so only title remains.
	if len(got) != 1 || got[0] != "title" {
		t.Errorf("RequiredUserFields = %v, want [title]", got)
	}
}

func TestBuildCoercesPrimitives(t *testing.T) {
	ts := loadBlogSchema(t)
	res, err := ts.Build(BuildInput{
		Title:  "Hello",
		Fields: []string{"introduction:An intro", "image:42"},
	}, Create)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if res.Body["title"] != "Hello" {
		t.Errorf("title = %v", res.Body["title"])
	}
	if res.Body["introduction"] != "An intro" {
		t.Errorf("introduction = %v, want string", res.Body["introduction"])
	}
	if res.Body["image"] != int64(42) {
		t.Errorf("image = %#v, want int64(42)", res.Body["image"])
	}
}

func TestBuildValueWithColonPreserved(t *testing.T) {
	ts := loadBlogSchema(t)
	res, err := ts.Build(BuildInput{
		Title:  "T",
		Fields: []string{"introduction:see http://example.com/x"},
	}, Create)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if res.Body["introduction"] != "see http://example.com/x" {
		t.Errorf("value with colon mangled: %v", res.Body["introduction"])
	}
}

func TestBuildMissingRequiredErrors(t *testing.T) {
	ts := loadBlogSchema(t)
	_, err := ts.Build(BuildInput{Fields: []string{"introduction:x"}}, Create)
	if err == nil {
		t.Fatal("expected error for missing required title")
	}
}

func TestBuildUnknownFieldWarns(t *testing.T) {
	ts := loadBlogSchema(t)
	res, err := ts.Build(BuildInput{Title: "T", Fields: []string{"nonsense:value"}}, Create)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Error("expected a warning for an unknown field")
	}
	if res.Body["nonsense"] != "value" {
		t.Error("unknown field should still pass through as a string")
	}
}

func TestBuildCompositeFieldWarns(t *testing.T) {
	ts := loadBlogSchema(t)
	res, err := ts.Build(BuildInput{Title: "T", Fields: []string{"body:some text"}}, Create)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Error("expected a warning for a composite (StreamField) field")
	}
}

func TestBuildBadFieldSyntaxErrors(t *testing.T) {
	ts := loadBlogSchema(t)
	if _, err := ts.Build(BuildInput{Title: "T", Fields: []string{"noseparator"}}, Create); err == nil {
		t.Error("expected error for --field without a colon")
	}
}

func TestPatchAllowsPartial(t *testing.T) {
	ts := loadBlogSchema(t)
	// Patch must not require title.
	res, err := ts.Build(BuildInput{Fields: []string{"introduction:x"}}, Patch)
	if err != nil {
		t.Fatalf("Build(Patch): %v", err)
	}
	if res.Body["introduction"] != "x" {
		t.Error("patch should include the supplied field")
	}
}
