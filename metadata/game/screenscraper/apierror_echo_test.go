package screenscraper_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata/game/screenscraper/v2"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak credentials in Error().
func TestAPIErrorDoesNotEchoRequestQuery(t *testing.T) {
	t.Parallel()

	echoed := make(chan string, 1)
	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		body := "401 Unauthorized for " + r.URL.RequestURI()
		echoed <- body
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write echo: %v", err)
		}
	})

	_, err := c.GetSystems(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *screenscraper.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *screenscraper.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "screenscraper: 401 Unauthorized"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	_, rawQuery, ok := strings.Cut(body, "?")
	if !ok {
		t.Fatalf("echoed response lacks request query: %q", body)
	}
	query, parseErr := url.ParseQuery(rawQuery)
	if parseErr != nil {
		t.Fatalf("parse echoed query: %v", parseErr)
	}
	for _, name := range []string{"devid", "devpassword", "ssid", "sspassword"} {
		value := query.Get(name)
		if value == "" {
			t.Fatalf("request missing credential parameter %s", name)
		}
		if strings.Contains(text, value) {
			t.Errorf("Error() = %q leaks credential parameter %s", text, name)
		}
	}
}
