package utils

import (
	"strings"
	"testing"
)

// TestGenerateASCII_InvalidBanner verifies error handling for invalid banner styles
func TestGenerateASCII_InvalidBanner(t *testing.T) {
	_, err := GenerateASCII("test", "invalid")
	if err == nil {
		t.Errorf("Expected error for invalid banner, got nil")
	}
	if !strings.Contains(err.Error(), "invalid banner style") {
		t.Errorf("Expected 'invalid banner style' in error, got %q", err.Error())
	}
}

// TestCleanText verifies text cleaning and line normalization
func TestCleanText(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedLength int
		expectedFirst  string
	}{
		{
			name:           "Unix line endings",
			input:          "line1\nline2\nline3",
			expectedLength: 3,
			expectedFirst:  "line1",
		},
		{
			name:           "Windows line endings",
			input:          "line1\r\nline2\r\nline3",
			expectedLength: 3,
			expectedFirst:  "line1",
		},
		{
			name:           "Old Mac line endings",
			input:          "line1\rline2\rline3",
			expectedLength: 3,
			expectedFirst:  "line1",
		},
		{
			name:           "Mixed line endings",
			input:          "line1\nline2\r\nline3\rline4",
			expectedLength: 4,
			expectedFirst:  "line1",
		},
		{
			name:           "Empty string",
			input:          "",
			expectedLength: 1,
			expectedFirst:  "",
		},
		{
			name:           "Single line",
			input:          "single",
			expectedLength: 1,
			expectedFirst:  "single",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanText(tt.input)

			if len(result) != tt.expectedLength {
				t.Errorf("Expected length %d, got %d", tt.expectedLength, len(result))
			}

			if len(result) > 0 && result[0] != tt.expectedFirst {
				t.Errorf("Expected first element %q, got %q", tt.expectedFirst, result[0])
			}
		})
	}
}

// BenchmarkCleanText measures text cleaning performance
func BenchmarkCleanText(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cleanText("Hello\r\nWorld\r\nTest\r\n")
	}
}

