package providers

import (
	"testing"
)

func TestIsCustomEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		model          string
		expectedCustom bool
		expectedRegion string
		expectedPath   string
	}{
		{
			name:           "Valid custom endpoint path",
			model:          "projects/404419694052/locations/europe-west4/endpoints/8430995788158468096",
			expectedCustom: true,
			expectedRegion: "europe-west4",
			expectedPath:   "projects/404419694052/locations/europe-west4/endpoints/8430995788158468096",
		},
		{
			name:           "Valid custom endpoint path with us-central1",
			model:          "projects/123456/locations/us-central1/endpoints/789012",
			expectedCustom: true,
			expectedRegion: "us-central1",
			expectedPath:   "projects/123456/locations/us-central1/endpoints/789012",
		},
		{
			name:           "Valid custom endpoint path with asia-northeast1",
			model:          "projects/test-project/locations/asia-northeast1/endpoints/my-endpoint",
			expectedCustom: true,
			expectedRegion: "asia-northeast1",
			expectedPath:   "projects/test-project/locations/asia-northeast1/endpoints/my-endpoint",
		},
		{
			name:           "Standard Claude model name",
			model:          "claude-3-sonnet@20240229",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Standard Gemini model name",
			model:          "google/gemini-2.0-flash-001",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Simple model name",
			model:          "text-bison",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Invalid endpoint path - missing projects",
			model:          "locations/europe-west4/endpoints/123456",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Invalid endpoint path - missing locations",
			model:          "projects/123456/endpoints/789012",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Invalid endpoint path - missing endpoints",
			model:          "projects/123456/locations/us-central1",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Empty model string",
			model:          "",
			expectedCustom: false,
			expectedRegion: "",
			expectedPath:   "",
		},
		{
			name:           "Custom endpoint with Claude in the path",
			model:          "projects/123/locations/us-east1/endpoints/claude-finetuned",
			expectedCustom: true,
			expectedRegion: "us-east1",
			expectedPath:   "projects/123/locations/us-east1/endpoints/claude-finetuned",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCustom, region, path := isCustomEndpoint(tt.model)

			if isCustom != tt.expectedCustom {
				t.Errorf("isCustomEndpoint(%q) isCustom = %v, want %v", tt.model, isCustom, tt.expectedCustom)
			}

			if region != tt.expectedRegion {
				t.Errorf("isCustomEndpoint(%q) region = %q, want %q", tt.model, region, tt.expectedRegion)
			}

			if path != tt.expectedPath {
				t.Errorf("isCustomEndpoint(%q) path = %q, want %q", tt.model, path, tt.expectedPath)
			}
		})
	}
}
