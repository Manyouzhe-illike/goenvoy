package audiodb_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/music/audiodb/v2"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak the API key in Error().
func TestAPIErrorDoesNotEchoRequestQuery(t *testing.T) {
	t.Parallel()

	const apiKey = "test-api-key"
	echoed := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := "401 Unauthorized for " + r.URL.RequestURI()
		echoed <- body
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write echo: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	c := audiodb.New(apiKey, metadata.WithBaseURL(srv.URL))

	_, err := c.SearchArtist(context.Background(), "private-artist")
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *audiodb.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *audiodb.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "audiodb: 401 Unauthorized"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	if !strings.Contains(body, apiKey) || !strings.Contains(body, "private-artist") {
		t.Fatalf("echoed body lacks request URL: %q", body)
	}
	if strings.Contains(text, apiKey) {
		t.Errorf("Error() = %q leaks the API key", text)
	}
	if strings.Contains(text, "private-artist") {
		t.Errorf("Error() = %q leaks the request query", text)
	}
}
