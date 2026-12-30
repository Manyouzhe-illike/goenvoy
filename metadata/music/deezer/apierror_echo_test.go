package deezer_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/music/deezer"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak the access token in Error().
func TestAPIErrorDoesNotEchoRequestQuery(t *testing.T) {
	t.Parallel()

	const accessToken = "test-access-token"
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
	c := deezer.NewWithToken(accessToken, metadata.WithBaseURL(srv.URL))

	_, err := c.Search(context.Background(), "private-query", 1, 0)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *deezer.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *deezer.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "deezer: 401 Unauthorized"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	if !strings.Contains(body, accessToken) || !strings.Contains(body, "private-query") {
		t.Fatalf("echoed body lacks request URL: %q", body)
	}
	if strings.Contains(text, accessToken) {
		t.Errorf("Error() = %q leaks the access token", text)
	}
	if strings.Contains(text, "private-query") {
		t.Errorf("Error() = %q leaks the request query", text)
	}
}
