package fixture

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// newRequestWithContext stands for the module-local request constructor.
func newRequestWithContext(ctx context.Context, method, raw string, _ any) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, raw, http.NoBody)
}

// sendFailure exercises the URL in the error of a failed request.
func sendFailure(ctx context.Context, client *http.Client, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: %w", raw, err) // $ Alert
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("get " + raw + ": " + resp.Status) // $ Alert
	}
	return resp.Body.Close()
}

// assigned exercises the assignment form and a transformed URL.
func assigned(ctx context.Context, raw string) error {
	var req *http.Request
	var err error
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	return fmt.Errorf("%s %s", req.Method, strings.TrimSpace(raw)) // $ Alert
}

// helper exercises the module-local request constructor.
func helper(ctx context.Context, raw string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	return fmt.Errorf("%s %s", req.Method, raw) // $ Alert
}

// helperAssigned exercises the assignment form of the module-local constructor.
func helperAssigned(ctx context.Context, raw string) error {
	var req *http.Request
	var err error
	req, err = newRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	return fmt.Errorf("%s %s", req.Method, raw) // $ Alert
}

// named exercises an error that names the operation, not the URL.
func named(ctx context.Context, client *http.Client, base, path string) error {
	raw := base + path
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: %w", path, err)
	}
	return resp.Body.Close()
}

// urlField exercises error text built from the URL field of the request.
func urlField(ctx context.Context, hc *http.Client, target string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: failed", req.URL) // $ Alert
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("bad status from " + req.URL.String()) // $ Alert
	}
	return fmt.Errorf("get %s: status %d", req.Method, resp.StatusCode)
}

// aliased exercises the URL under another name.
func aliased(ctx context.Context, client *http.Client, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		saved := raw
		return fmt.Errorf("get %s", saved) // $ Alert
	}
	return resp.Body.Close()
}

// fieldAliased exercises the URL field of the request under another name.
func fieldAliased(ctx context.Context, client *http.Client, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		saved := req.URL
		return fmt.Errorf("get %s", saved) // $ Alert
	}
	return resp.Body.Close()
}

// reassigned exercises a URL variable that holds other text by then.
func reassigned(ctx context.Context, client *http.Client, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		raw = "GET items"
		return fmt.Errorf("get %s", raw)
	}
	return resp.Body.Close()
}

// parsed exercises the parsed URL whose text built the request.
func parsed(ctx context.Context, client *http.Client, u *url.URL) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get %v: failed", u) // $ Alert
	}
	return resp.Body.Close()
}

// expression exercises a URL expression that the error repeats.
func expression(ctx context.Context, client *http.Client, base, path string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+path, http.NoBody)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: failed", base+"/"+path) // $ Alert
	}
	return resp.Body.Close()
}

// authClient stands for a client that keeps its token URL in a field.
type authClient struct {
	authURL string
	parsed  *url.URL
	http    *http.Client
}

// httpClient returns the HTTP client.
func (c *authClient) httpClient() *http.Client { return c.http }

// fieldURL exercises a URL kept in a client field: the field is URL text, an error from a call on the client is not.
func (c *authClient) fieldURL(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.authURL, http.NoBody)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("token request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token request to %s: status %d", c.authURL, resp.StatusCode) // $ Alert
	}
	return resp.Body.Close()
}

// helperParsed exercises the parsed URL and the request URL field after the module-local constructor, and its error.
func helperParsed(ctx context.Context, client *http.Client, u *url.URL) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("build: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get %v: failed", u) // $ Alert
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get %s: status %d", req.URL, resp.StatusCode) // $ Alert
	}
	return fmt.Errorf("get: status %d", resp.StatusCode)
}

// helperExpression exercises a URL expression after the module-local constructor.
func helperExpression(ctx context.Context, base, path string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, base+"/"+path, nil)
	if err != nil {
		return err
	}
	return fmt.Errorf("%s %s", req.Method, base+"/"+path) // $ Alert
}

// eitherURL exercises one of two texts that can become the request URL.
func eitherURL(ctx context.Context, first, second string, mirror bool) error {
	raw := first
	if mirror {
		raw = second
	}
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	return errors.New("get " + first) // $ Alert
}

// movedBefore exercises the text that the field held before the request URL was written to it.
func (c *authClient) movedBefore(ctx context.Context, next string) error {
	old := c.authURL
	c.authURL = next
	if _, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authURL, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	return fmt.Errorf("moved from %s", old)
}

// movedAfter exercises the text that is written to the field after the request.
func (c *authClient) movedAfter(ctx context.Context) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authURL, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	c.authURL = "token endpoint"
	return fmt.Errorf("moved to %s", c.authURL)
}

// parsedField exercises a parsed URL kept in a client field.
func (c *authClient) parsedField(ctx context.Context) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodPost, c.parsed.String(), http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	return fmt.Errorf("get %v: failed", c.parsed) // $ Alert
}

// parsedAliased exercises a parsed URL that builds the request under another name.
func parsedAliased(ctx context.Context, u *url.URL) error {
	target := u
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	return fmt.Errorf("get %v: failed", u) // $ Alert
}

// copied exercises the URL field of a copied request.
func copied(ctx context.Context, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	again := req.Clone(ctx)
	return fmt.Errorf("get %s: failed", again.URL) // $ Alert
}

// hostAndPort exercises the parts of the URL that hold no credential.
func hostAndPort(ctx context.Context, raw string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	return fmt.Errorf("get %s port %s: failed", req.URL.Hostname(), req.URL.Port())
}

// aboutURL exercises facts about the URL that do not repeat it.
func aboutURL(ctx context.Context, raw string) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	return fmt.Errorf("get: failed, length %d, first byte %d, https %t", len(raw), raw[0], strings.HasPrefix(raw, "https:"))
}

// parsedMoved exercises a parsed URL that replaces the one of the request in its field.
func (c *authClient) parsedMoved(ctx context.Context, next *url.URL) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodPost, c.parsed.String(), http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	c.parsed = next
	return fmt.Errorf("moved to %v", c.parsed)
}

// wrapped exercises an error that wraps the one with the URL: the inner one is reported.
func wrapped(ctx context.Context, raw string) error {
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody); err != nil {
		return errors.New("build: invalid request URL")
	}
	inner := fmt.Errorf("get %s", raw) // $ Alert
	return fmt.Errorf("fetch: %w", inner)
}
