package client

import (
	"os"
	"path/filepath"
	"testing"
)

// fixture reads a captured API response from testdata/fixtures.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}
	return b
}

func TestParseAPIError(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		fixture    string
		wantCode   string
		wantDetail string
	}{
		{
			name:       "unauthorized detail",
			status:     401,
			fixture:    "error_401.json",
			wantDetail: "Unauthorized",
		},
		{
			name:       "authentication failed error+message",
			status:     401,
			fixture:    "auth_error_401.json",
			wantCode:   "authentication_failed",
			wantDetail: "Invalid username or password",
		},
		{
			name:       "not found detail",
			status:     404,
			fixture:    "error_404.json",
			wantDetail: "Not Found: Page not found",
		},
		{
			name:       "validation error+message",
			status:     422,
			fixture:    "create_error_422.json",
			wantCode:   "validation_error",
			wantDetail: "type and parent are required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := parseAPIError(tc.status, fixture(t, tc.fixture))
			if e.StatusCode != tc.status {
				t.Errorf("StatusCode = %d, want %d", e.StatusCode, tc.status)
			}
			if e.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", e.Code, tc.wantCode)
			}
			if e.Detail != tc.wantDetail {
				t.Errorf("Detail = %q, want %q", e.Detail, tc.wantDetail)
			}
		})
	}
}

func TestParseAPIErrorNonJSON(t *testing.T) {
	e := parseAPIError(500, []byte("  internal server error\n"))
	if e.Detail != "internal server error" {
		t.Errorf("Detail = %q, want trimmed plain text", e.Detail)
	}
}
