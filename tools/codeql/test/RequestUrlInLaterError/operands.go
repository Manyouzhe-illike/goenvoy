package fixture

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// report hands an error on.
func report(err error) error { return err }

// reportWith hands an error on next to its request.
func reportWith(_ *http.Request, err error) error { return err }

// inspected hands the URL to report before each comparison.
func inspected(ctx context.Context, raw string) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	switch {
	case report(fmt.Errorf("get %s", raw)) != nil: // $ Alert
		return true
	case report(errors.New("get "+raw)) == context.Canceled: // $ Alert
		return true
	case report(fmt.Errorf("get %s", req.URL)) != nil: // $ Alert
		return true
	case strings.Contains(report(fmt.Errorf("get %s", raw)).Error(), "x"): // $ Alert
		return true
	}
	return len(report(fmt.Errorf("get %s", raw)).Error()) > 0 // $ Alert
}

// besideRequest passes the error next to the request.
func besideRequest(ctx context.Context, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	return reportWith(req, fmt.Errorf("get %s", raw)) // $ Alert
}

// ifInitializer sends the request in an if statement.
func ifInitializer(ctx context.Context, raw string, c *http.Client) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if _, err := c.Do(req); err != nil {
		return fmt.Errorf("get %s: %w", raw, err) // $ Alert
	}
	return nil
}

// formats builds the text and the format before the error.
func formats(ctx context.Context, raw string, cause error) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	if cause != nil {
		return fmt.Errorf("get "+raw+": %w", cause) // $ Alert
	}
	msg := fmt.Sprintf("get %s", raw)
	return errors.New(msg) // $ Alert
}

// restoredInBranch restores the URL in a branch.
func restoredInBranch(ctx context.Context, raw string, restore bool) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	name := "op"
	if restore {
		name = raw
	}
	return errors.New(name) // $ Alert
}

// parsedURL prints a parsed URL, whose Redacted form still holds the query.
func parsedURL(ctx context.Context, u *url.URL, redact bool) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	if redact {
		return errors.New(u.Redacted()) // $ Alert
	}
	return errors.New(u.String()) // $ Alert
}

// partsOnly prints the method, scheme and host.
func partsOnly(ctx context.Context, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	p, err := url.Parse(raw)
	if err != nil {
		return errors.New("parse: invalid URL")
	}
	return fmt.Errorf("%s failed at %s host %s", req.Method, p.Scheme, p.Host)
}
