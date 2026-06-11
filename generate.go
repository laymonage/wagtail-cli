//go:build generate

// This file hosts the code-generation pipeline. It is excluded from normal builds by
// the `generate` build tag; `go generate ./...` picks up the directives below. Paths
// are relative to the repo root (this file's directory).
//
// The pipeline is two pure-Go steps, no external toolchain:
//  1. downconvert: rewrite the 3.1 spec (api/openapi.json) to 3.0 (api/openapi-3.0.json)
//  2. oapi-codegen: generate internal/api/api_gen.go from the 3.0 spec
//
// The oapi-codegen tool version is pinned via the `tool` directive in go.mod.
package main

//go:generate go run ./tools/downconvert ./api/openapi.json ./api/openapi-3.0.json
//go:generate go tool oapi-codegen -config ./api/codegen.yaml ./api/openapi-3.0.json
