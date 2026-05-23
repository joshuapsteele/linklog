package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchYouTubeOEmbed(t *testing.T) {
	oldEndpoint := youtubeOEmbedEndpoint
	t.Cleanup(func() { youtubeOEmbedEndpoint = oldEndpoint })
	youtubeOEmbedEndpoint = "https://oembed.test/youtube"

	var requestedURL string
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(req.URL.String(), youtubeOEmbedEndpoint) {
			t.Fatalf("unexpected oEmbed endpoint: %s", req.URL.String())
		}
		if got := req.Header.Get("Accept"); got != "application/json" {
			t.Fatalf("unexpected Accept header: %q", got)
		}
		if got := req.Header.Get("User-Agent"); got == "" {
			t.Fatal("expected User-Agent header")
		}

		r := httptest.NewRequest(req.Method, req.URL.String(), nil)
		requestedURL = r.URL.Query().Get("url")
		body := `{"title":"Real Video Title","provider_name":"YouTube","thumbnail_url":"https://i.ytimg.com/vi/example/hqdefault.jpg"}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
		}, nil
	})}

	meta, ok := fetchYouTubeOEmbed(client, "https://www.youtube.com/watch?v=D1dJlbKR8JE")

	if !ok {
		t.Fatal("expected YouTube oEmbed metadata")
	}
	if requestedURL != "https://www.youtube.com/watch?v=D1dJlbKR8JE" {
		t.Fatalf("unexpected oEmbed URL query: %q", requestedURL)
	}
	if meta.Title != "Real Video Title" {
		t.Fatalf("expected oEmbed title, got %q", meta.Title)
	}
	if meta.SiteName != "YouTube" {
		t.Fatalf("expected YouTube site name, got %q", meta.SiteName)
	}
	if meta.ImageURL != "https://i.ytimg.com/vi/example/hqdefault.jpg" {
		t.Fatalf("expected thumbnail URL, got %q", meta.ImageURL)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestIsYouTubeURL(t *testing.T) {
	tests := map[string]bool{
		"https://www.youtube.com/watch?v=D1dJlbKR8JE": true,
		"https://m.youtube.com/watch?v=D1dJlbKR8JE":   true,
		"https://youtu.be/D1dJlbKR8JE":                true,
		"https://www.youtube-nocookie.com/embed/id":   true,
		"https://notyoutube.com/watch?v=id":           false,
		"https://youtube.com.example/watch?v=id":      false,
		"https://example.com/youtube":                 false,
	}

	for rawURL, want := range tests {
		if got := isYouTubeURL(rawURL); got != want {
			t.Fatalf("isYouTubeURL(%q) = %v, want %v", rawURL, got, want)
		}
	}
}
