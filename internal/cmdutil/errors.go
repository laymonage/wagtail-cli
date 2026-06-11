package cmdutil

import (
	"errors"

	"github.com/wagtail/wagtail-cli/internal/client"
)

// Process exit codes, mirroring wagapi's convention so agents can branch on failure
// class. ExitOK/ExitUsage are documented here for completeness even though success is
// implicit and usage errors are produced by cobra.
const (
	ExitOK         = 0
	ExitUsage      = 2 // bad flags/args (cobra default)
	ExitAuth       = 3 // not authenticated / 401
	ExitNotFound   = 4 // 404
	ExitValidation = 5 // 422 validation error
	ExitAPI        = 6 // other API error
	ExitRuntime    = 7 // local/runtime error (config, network, decode)
)

// ExitCodeFor maps an error to a process exit code by inspecting *client.APIError.
func ExitCodeFor(err error) int {
	if apiErr, ok := errors.AsType[*client.APIError](err); ok {
		switch apiErr.StatusCode {
		case 401:
			return ExitAuth
		case 404:
			return ExitNotFound
		case 422:
			return ExitValidation
		default:
			return ExitAPI
		}
	}
	return ExitRuntime
}
