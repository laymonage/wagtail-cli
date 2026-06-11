# wagtail-cli

Command-line client for the [Wagtail CMS](https://wagtail.org) API v3.
Written in Go, shipped (eventually) as a platform-specific Python wheel so Python
developers can `pip install` it.

> **Status:** early development. The read path (auth, schema discovery, listing and
> retrieving pages) and the page write path (create/update/delete/publish, primitive
> fields) are implemented. Rich text and StreamField authoring, images/snippets, and
> packaging are planned — see [the roadmap](#roadmap).

## Quick start

```sh
# Authenticate (password is prompted, never passed as a flag)
wagtail-cli api auth login --api-url http://localhost:8000/api/v3 --username admin

# Discover page types and one type's field schema
wagtail-cli api schema
wagtail-cli api schema blog.BlogPage

# List and inspect pages
wagtail-cli api pages list --limit 10
wagtail-cli api pages list --type blog.BlogPage --status live
wagtail-cli api pages get 62

# Create, update, publish, and delete pages
# --parent accepts a page id or a url path; field values are coerced to the
# page type's primitive types using its schema.
wagtail-cli api pages create blog.BlogPage --parent /blog/ --title "Hello" \
  --field introduction:"A short intro"
wagtail-cli api pages create blog.BlogPage --parent 61 --title "Hello" --publish
wagtail-cli api pages update 62 --title "Edited title"
wagtail-cli api pages publish 62
wagtail-cli api pages unpublish 62
wagtail-cli api pages delete 62 --yes
```

## Output: human or JSON

By default output is a human-readable table on a terminal and **JSON when piped** —
so agents and scripts can just pipe to `jq`:

```sh
wagtail-cli api pages list | jq '.items[].title'
```

Force either form with `--json` or `--human`.

## Configuration & profiles

Settings resolve with the precedence **flag → environment → config file**:

| Setting  | Flag        | Environment         | Config file                              |
|----------|-------------|---------------------|------------------------------------------|
| API URL  | `--api-url` | `WAGTAIL_API_URL`   | `~/.config/wagtail/config.toml`          |
| Token    | _(none)_    | `WAGTAIL_API_TOKEN` | `~/.config/wagtail/credentials.toml` (0600) |
| Profile  | `--profile` | `WAGTAIL_PROFILE`   | —                                        |

Profiles let you keep separate dev/staging/prod credentials:

```sh
wagtail-cli --profile staging api auth login --api-url https://staging.example.com/api/v3
wagtail-cli --profile staging api pages list
```

Config files live under `$XDG_CONFIG_HOME/wagtail/` (falling back to
`~/.config/wagtail/`). The credentials file is written `0600`.

## Exit codes

For scripting and agent error handling:

| Code | Meaning                          |
|------|----------------------------------|
| 0    | success                          |
| 2    | usage error (bad flags/args)     |
| 3    | not authenticated / HTTP 401     |
| 4    | not found / HTTP 404             |
| 5    | validation error / HTTP 422      |
| 6    | other API error                  |
| 7    | local/runtime error              |

## Development

The CLI is written in Go; the Python packaging is managed with
[uv](https://docs.astral.sh/uv/).

```sh
# Go: the CLI itself
go build -o wagtail-cli .   # build
go test ./...               # test
go generate ./...           # regenerate the API client (see below)

# Python packaging: build an installable wheel (compiles the Go binary via the
# custom Hatchling build hook and bundles it onto PATH).
uv build --wheel            # -> dist/wagtail_cli-<ver>-py3-none-<platform>.whl
uv sync                     # set up the Python-side dev environment (no Go compile)
uv run ruff check .         # lint the Python (build hook + stub)
uv run ruff format .        # format the Python
```

To try the wheel in a throwaway environment:

```sh
uv venv /tmp/wcli && uv pip install --python /tmp/wcli dist/*.whl
/tmp/wcli/bin/wagtail-cli --version
```

### Packaging

The wheel is **platform-specific** (`py3-none-<platform>`) — ABI-agnostic but tied to
one OS/arch, since it carries a compiled Go binary rather than Python code. The build
hook (`hatch_build.py`) compiles `wagtail-cli` for the host platform by default; set
the standard Go `GOOS`/`GOARCH` env vars to cross-compile (e.g.
`GOOS=linux GOARCH=amd64 uv build --wheel`). The binary is installed as a
[shared script](https://hatch.pypa.io/latest/plugins/builder/wheel/) so it lands in the
environment's `bin/` (`Scripts/` on Windows). No sdist is published — building from
source requires the Go toolchain.

The version is defined once, as `__version__` in `wagtail_cli/__init__.py`. Hatchling
reads it (`[tool.hatch.version]`) for the wheel/metadata, and the build hook injects
the same value into the Go binary via `-ldflags`, so `wagtail-cli --version` always
matches the wheel.

### Code generation

The low-level API client (`internal/api`) is generated from `api/openapi.json` (the
Wagtail API v3's OpenAPI 3.1 spec). The pipeline is pure Go, run via
`go generate ./...`:

1. `tools/downconvert` rewrites the 3.1 spec to 3.0 (`api/openapi-3.0.json`), since
   oapi-codegen does not yet support 3.1. It handles exactly the constructs Wagtail
   uses: `type:[...,"null"]` → `nullable`, and `anyOf:[{X},{null}]` → `X` + nullable.
2. [`oapi-codegen`](https://github.com/oapi-codegen/oapi-codegen) (pinned via the
   `tool` directive in `go.mod`) generates the typed models and HTTP client.

The generated file is committed, so contributors can build without running codegen.
CI verifies `go generate ./...` produces no diff.

### Architecture

- `cmd/` — Cobra commands; thin flag-parsing + rendering, no business logic.
- `internal/client/` — the only package that talks to the network; wraps the generated
  client with friendly methods, injects the bearer token, parses errors.
- `internal/config/` — settings + credential resolution and storage.
- `internal/output/` — table vs JSON rendering (auto-detects a TTY).
- `internal/api/` — generated, do not edit by hand.
- `testdata/fixtures/` — real API responses captured from a live server; the spec for
  the parts the OpenAPI doc doesn't describe. See its README.

## Roadmap

1. ✅ Read path: auth, schema, pages list/get.
2. ✅ Write path (primitives): pages create/update/delete/publish/unpublish.
3. ✅ Python wheel packaging — bundle the Go binary into a platform-specific wheel,
   installable locally (`pip install`), so the whole approach is proven end-to-end
   before more API surface is added.
4. Rich text fields, then StreamField authoring from the CLI.
5. Images (multipart upload) and snippets.
6. Cross-platform build matrix + CI (publish wheels per OS/arch).
7. Optional delegation from Wagtail core's `wagtail` command (`wagtail api ...`).
