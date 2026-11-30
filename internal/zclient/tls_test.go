package zclient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// tlsFake answers the REST login route over HTTPS with the self-signed
// certificate httptest generates.
func tlsFake(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/users/login") {
			io.WriteString(w, `{"status":"success","token":"minted"}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// SetInsecureTLS is curl -k semantics: a self-signed certificate fails the
// default client, succeeds only when verification is explicitly disabled,
// and disabling can be undone.
func TestSetInsecureTLS_SelfSignedCert(t *testing.T) {
	srv := tlsFake(t)

	c := New(srv.URL, "admin", "pw")
	err := c.Login()
	if err == nil {
		t.Fatal("default client must reject a self-signed certificate")
	}
	if !strings.Contains(err.Error(), "certificate") {
		t.Errorf("expected a certificate error, got: %v", err)
	}

	c2 := New(srv.URL, "admin", "pw")
	c2.SetInsecureTLS(true)
	if err := c2.Login(); err != nil {
		t.Fatalf("SetInsecureTLS(true) must accept the self-signed certificate: %v", err)
	}
	if c2.Token != "minted" {
		t.Errorf("token = %q, want %q", c2.Token, "minted")
	}

	c2.SetInsecureTLS(false)
	c2.Token = ""
	if err := c2.Login(); err == nil {
		t.Error("SetInsecureTLS(false) must re-enable certificate verification")
	}
}
