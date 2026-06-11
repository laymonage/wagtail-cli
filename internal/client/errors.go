package client

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError represents a non-2xx response from the Wagtail API v3. The API is built
// with django-ninja and returns a few distinct error shapes (all observed in
// testdata/fixtures):
//
//	401 {"detail": "Unauthorized"}
//	401 {"error": "authentication_failed", "message": "Invalid username or password"}
//	404 {"detail": "Not Found: Page not found"}
//	422 {"error": "validation_error", "message": "type and parent are required"}
//
// We parse all of these into a single type and render a human message that prefers the
// most specific field available.
type APIError struct {
	StatusCode int
	Code       string            // ninja "error" slug, when present (e.g. "validation_error")
	Detail     string            // "detail" or "message" text
	Fields     map[string]any    // field-keyed validation errors, when present
	Raw        json.RawMessage   // the undecoded body, for --verbose / debugging
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "API error (HTTP %d)", e.StatusCode)
	if e.Code != "" {
		fmt.Fprintf(&b, " [%s]", e.Code)
	}
	if e.Detail != "" {
		fmt.Fprintf(&b, ": %s", e.Detail)
	}
	for field, msg := range e.Fields {
		fmt.Fprintf(&b, "\n  - %s: %v", field, msg)
	}
	return b.String()
}

// parseAPIError builds an APIError from a non-2xx response body. It is tolerant: if the
// body doesn't match any known shape, the raw text becomes the detail.
func parseAPIError(status int, body []byte) *APIError {
	e := &APIError{StatusCode: status, Raw: json.RawMessage(body)}

	var envelope struct {
		Detail  any    `json:"detail"`
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		// Not JSON — surface the raw text (trimmed) so the user sees *something*.
		e.Detail = strings.TrimSpace(string(body))
		return e
	}

	e.Code = envelope.Error
	switch d := envelope.Detail.(type) {
	case string:
		e.Detail = d
	case map[string]any:
		// django-ninja can return field-keyed validation maps under "detail".
		e.Fields = d
	}
	if e.Detail == "" {
		e.Detail = envelope.Message
	}
	if e.Detail == "" && len(e.Fields) == 0 && e.Code == "" {
		e.Detail = strings.TrimSpace(string(body))
	}
	return e
}

// isSuccess reports whether the status code is a 2xx.
func isSuccess(code int) bool { return code >= 200 && code < 300 }
