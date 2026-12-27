package fixture

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// closeNewServer exercises a direct Close on an httptest.NewServer variable.
func closeNewServer(h http.Handler) {
	srv := httptest.NewServer(h)
	// ruleid: closed-test-server
	srv.Close()
}

// closeServerInIf exercises a Close inside an if block.
func closeServerInIf(h http.Handler, drop bool) {
	srv := httptest.NewServer(h)
	if drop {
		// ruleid: closed-test-server
		srv.Close()
	}
}

// closeTLSServer exercises a direct Close on an httptest.NewTLSServer variable.
func closeTLSServer(h http.Handler) {
	srv := httptest.NewTLSServer(h)
	// ruleid: closed-test-server
	srv.Close()
}

// closeUnstartedServer exercises a direct Close on an httptest.NewUnstartedServer variable.
func closeUnstartedServer(h http.Handler) {
	srv := httptest.NewUnstartedServer(h)
	srv.Start()
	// ruleid: closed-test-server
	srv.Close()
}

// closeServerParam exercises a direct Close on a *httptest.Server parameter.
func closeServerParam(srv *httptest.Server) {
	// ruleid: closed-test-server
	srv.Close()
}

// closeListener exercises a direct Close on a net.Listen listener.
func closeListener() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: closed-test-server
	return ln.Close()
}

// closeAssignedListener exercises a direct Close on an assigned net.Listen variable.
func closeAssignedListener() error {
	var ln net.Listener
	var err error
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: closed-test-server
	return ln.Close()
}

// deferServerClose exercises a deferred Close on an httptest.NewServer variable.
func deferServerClose(h http.Handler) {
	srv := httptest.NewServer(h)
	// ok: closed-test-server
	defer srv.Close()
}

// deferParamClose exercises a deferred Close on a *httptest.Server parameter.
func deferParamClose(srv *httptest.Server) {
	// ok: closed-test-server
	defer srv.Close()
}

// cleanupServerMethod exercises passing srv.Close to t.Cleanup.
func cleanupServerMethod(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	// ok: closed-test-server
	t.Cleanup(srv.Close)
}

// cleanupServerFunc exercises closing a server inside a function literal passed to Cleanup.
func cleanupServerFunc(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	t.Cleanup(func() {
		// ok: closed-test-server
		srv.Close()
	})
}

// deferFuncClose exercises closing a server and listener inside deferred function literals.
func deferFuncClose(t *testing.T, h http.Handler) error {
	srv := httptest.NewServer(h)
	defer func() {
		// ok: closed-test-server
		srv.Close()
	}()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() {
		// ok: closed-test-server
		if closeErr := ln.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	return nil
}

// closeResponseBody exercises closing resp.Body in a function that also starts a server.
func closeResponseBody(t *testing.T, h http.Handler, resp *http.Response) error {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	// ok: closed-test-server
	return resp.Body.Close()
}

// closeAcceptedConn exercises closing an accepted net.Conn while Cleanup closes the listener.
func closeAcceptedConn(t *testing.T) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	t.Cleanup(func() {
		// ok: closed-test-server
		if closeErr := ln.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	// ok: closed-test-server
	return conn.Close()
}

// closeFile exercises a direct Close on an os.File value.
func closeFile(f *os.File) error {
	// ok: closed-test-server
	return f.Close()
}
