// Package version exposes the CLI's build version, injected at build time via
// -ldflags "-X github.com/wagtail/wagtail-cli/internal/version.Version=...".
package version

// Version is the CLI version. It defaults to "dev" for local builds and is
// overwritten by the release build with the git tag.
var Version = "dev"
