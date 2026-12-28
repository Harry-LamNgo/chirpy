package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {

	tests := []struct {
		name      string
		header    string
		expectErr bool
		wantToken string
	}{
		{
			name:      "valid token",
			header:    "Bearer abc123",
			wantToken: "abc123",
			expectErr: false,
		},
		{
			name:      "valid JWT token",
			header:    "Bearer uyPhbGciOkJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0In0.sig",
			wantToken: "uyPhbGciOkJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0In0.sig",
			expectErr: false,
		},
		{
			name:      "extra whitespace after Bearer",
			header:    "Bearer      ioso456",
			wantToken: "ioso456",
			expectErr: false,
		},
		{
			name:      "missing Authorization header",
			header:    "",
			expectErr: true,
		},
		{
			name:      "no Bearer prefix",
			header:    "zooz999",
			expectErr: true,
		},
		{
			name:      "wrong prefix",
			header:    "Basic abc123",
			wantToken: "",
			expectErr: true,
		},
		{
			name:      "Bearer with no token",
			header:    "Bearer",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build the request headers from the test case.
			headers := http.Header{}
			if tt.header != "" {
				headers.Set("Authorization", tt.header)
			}

			// Test GetBearerToken
			token, err := GetBearerToken(headers)

			// -- Expected error - True
			if tt.expectErr {
				if err == nil {
					t.Errorf("Expected error, got token %s", token)
				}
				return
			}
			// -- Expected error - False
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if token != tt.wantToken {
				t.Errorf("Expected token %q, got %q", tt.wantToken, token)
			}
		})
	}

}
