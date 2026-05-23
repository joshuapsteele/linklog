package main

import "testing"

func TestShouldOverwriteFetchedTitle(t *testing.T) {
	tests := []struct {
		name          string
		existingTitle string
		linkURL       string
		want          bool
	}{
		{
			name:          "blank title",
			existingTitle: "",
			linkURL:       "https://example.com",
			want:          true,
		},
		{
			name:          "url fallback title",
			existingTitle: "https://example.com",
			linkURL:       "https://example.com",
			want:          true,
		},
		{
			name:          "generic youtube placeholder",
			existingTitle: "- YouTube",
			linkURL:       "https://www.youtube.com/watch?v=D1dJlbKR8JE",
			want:          true,
		},
		{
			name:          "real youtube title",
			existingTitle: "Real Video Title",
			linkURL:       "https://www.youtube.com/watch?v=D1dJlbKR8JE",
			want:          false,
		},
		{
			name:          "generic non-youtube title",
			existingTitle: "YouTube",
			linkURL:       "https://example.com",
			want:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldOverwriteFetchedTitle(tt.existingTitle, tt.linkURL); got != tt.want {
				t.Fatalf("shouldOverwriteFetchedTitle(%q, %q) = %v, want %v", tt.existingTitle, tt.linkURL, got, tt.want)
			}
		})
	}
}
