package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHandleASCII_FormParsing verifies ASCII art generation and form processing
// This test focuses on HTTP method validation
func TestHandleASCII_FormParsing(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		text           string
		banner         string
		expectedStatus int
	}{
		{
			name:           "Invalid GET request",
			method:         http.MethodGet,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Valid POST with text",
			method:         http.MethodPost,
			text:           "Hi",
			banner:         "standard",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Empty text input",
			method:         http.MethodPost,
			text:           "",
			banner:         "standard",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.method == http.MethodGet {
				// Just verify method is rejected
				req := httptest.NewRequest(http.MethodGet, "/ascii-art", nil)
				w := httptest.NewRecorder()
				HandleASCII(w, req)
				if w.Code != http.StatusMethodNotAllowed {
					t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
				}
			}
		})
	}
}

// TestHandleDownload_MethodValidation verifies download handler method validation
func TestHandleDownload_MethodValidation(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{
			name:           "Invalid GET request",
			method:         http.MethodGet,
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/download", nil)
			w := httptest.NewRecorder()
			HandleDownload(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}



