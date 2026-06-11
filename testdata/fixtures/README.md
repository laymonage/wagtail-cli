# API fixtures (Phase 0 capture)

Real responses captured from a live Wagtail API v3 (`bakerydemo`) at
`http://localhost:8000/api/v3/`. These are the **spec for the parts the OpenAPI
doc does not describe** (create/update payloads, schema-discovery responses).
Tokens are REDACTED. Refresh with the project's capture script if the API changes.

## What we learned

### Auth
- `POST /auth/token/` body `{username, password}` → `{token, username}` (`auth_token_response.json`).
- Errors (all django-ninja shaped):
  - `401 {"detail": "Unauthorized"}` — missing/invalid bearer (`error_401.json`).
  - `401 {"error": "authentication_failed", "message": "..."}` — bad credentials (`auth_error_401.json`).
  - `404 {"detail": "Not Found: ..."}` (`error_404.json`).
  - `422 {"error": "validation_error", "message": "..."}` (`create_error_422.json`).
  → The error parser must handle both `{detail}` and `{error, message}`.

### Schema discovery
- `GET /schema/` → `{"page_types": [{type, verbose_name, allowed_parent_types,
  allowed_subpage_types, fields_summary}]}` (`schema_list.json`).
- `GET /schema/{type}/` → `{type, create_schema, patch_schema, read_schema,
  richtext_fields, streamfield_blocks}` (`schema_blogpage.json`).
  - `create_schema`/`patch_schema`/`read_schema` are **full JSON Schema** documents
    (`$defs`, `properties`, `anyOf`, `default`, `title`, plus custom keys like
    `widget`, `snippet_type`). Much richer than the bare `200 OK` in the OpenAPI doc.
  - `create_schema.required` for blog.BlogPage = `["type", "parent", "title"]`.
  - `richtext_fields`: list of richtext field names.
  - `streamfield_blocks`: `{fieldname: [{type, schema}]}` describing each block.

### Pages
- `GET /pages/` → `{"items": [{id, title, slug, meta:{type, live,
  has_unpublished_changes, parent_id, url_path}}], "meta": {total_count}}`
  (`pages_list.json`). Table columns: id, type, title, live, slug.
- `GET /pages/{id}/` → flat object: top-level field values + `meta`
  (`page_get.json`). StreamField (`body`) is an array of `{type, value, id}`.
- **Create body is flat**: `{type, parent, title, ...fields}`. `parent` accepts an
  integer id OR a string path (`anyOf: [integer, string]`). Required: type, parent, title.
