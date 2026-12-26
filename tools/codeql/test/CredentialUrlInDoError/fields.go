package fixture

import (
	"context"
	"log"
	"net/http"
	"net/url"
)

// retryError wraps an error in a pointer receiver type.
type retryError struct{ cause error }

// Error returns the message of the wrapped cause.
func (e *retryError) Error() string { return e.cause.Error() }

// callResult pairs an error with a status text.
type callResult struct {
	err    error
	status string
}

// fieldClient extends keyClient with function fields.
type fieldClient struct {
	keyClient
	logf        func(string, ...any)
	scrub       func(error) error
	isRetryable func(error) bool
}

// pointerFieldWritten stores the Do error in a pointer field after construction.
func (c *keyClient) pointerFieldWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil {
		e := &retryError{}
		e.cause = err
		return e // $ Alert
	}
	return nil
}

// resultFieldWritten stores the Do error in a result struct field after declaration.
func (c *keyClient) resultFieldWritten(ctx context.Context) callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var res callResult
	res.err = err
	return res // $ Alert
}

// nestedFieldReturned returns a struct literal holding a pointer literal with the Do error.
func (c *keyClient) nestedFieldReturned(ctx context.Context) callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return callResult{err: &retryError{cause: err}} // $ Alert
}

// errorFieldLogged logs the error field of a result struct.
func (c *keyClient) errorFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{err: err, status: "x"}
	log.Print(o.err) // $ Alert
}

// rawQueryRead builds the request URL from the written RawQuery field.
func (c *keyClient) rawQueryRead(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+u.RawQuery, http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// stringAfterWrite builds the request URL from String after writing RawQuery.
func (c *keyClient) stringAfterWrite(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// fieldHookLogged passes the Do error to a function field without results.
func (c *fieldClient) fieldHookLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if _, err := c.http.Do(req); err != nil {
		c.logf("x: %v", err) // $ Alert
	}
}

// statusFieldLogged logs a sibling field beside the stored Do error.
func (c *keyClient) statusFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{err: err, status: "x"}
	log.Print(o.status)
}

// schemeAndHostRead builds a request from Scheme and Host after writing RawQuery.
func (c *keyClient) schemeAndHostRead(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	h := u.Scheme + "://" + u.Host
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h, http.NoBody)
	_, err = c.http.Do(req)
	return err
}

// scrubHookReturned returns the result of a function field that transforms the Do error.
func (c *fieldClient) scrubHookReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil {
		return c.scrub(err)
	}
	return nil
}

// retryHookChecked passes the Do error to a predicate function field.
func (c *fieldClient) retryHookChecked(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil && c.isRetryable(err) {
		return true
	}
	return false
}
