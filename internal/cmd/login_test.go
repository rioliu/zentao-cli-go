package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rioliu/zentao-cli-go/internal/profile"
)

// Usage-error matrix for login: these paths must exit 2 without any network.
func TestRunLogin_ArgValidation(t *testing.T) {
	t.Setenv("ZENTAO_NO_PROFILE", "1") // never resolve the developer's real profiles
	t.Setenv("ZENTAO_PASSWORD", "")
	t.Setenv("ZENTAO_TOKEN", "")
	t.Setenv("ZENTAO_URL", "")
	t.Setenv("ZENTAO_ACCOUNT", "")
	t.Setenv("ZENTAO_PROFILE", "")

	for _, tc := range []struct {
		name string
		args []string
	}{
		{"server without account", []string{"-s", "http://x"}},
		{"account without server", []string{"-u", "admin"}},
		{"password and stdin both", []string{"-s", "http://x", "-u", "a", "-p", "pw", "--password-stdin"}},
		{"no password source", []string{"-s", "http://x", "-u", "a"}},
		{"token and password", []string{"-s", "http://x", "-u", "a", "--token", "t", "-p", "pw"}},
		{"token and stdin", []string{"-s", "http://x", "-u", "a", "--token", "t", "--password-stdin"}},
		{"token and save-password", []string{"-s", "http://x", "-u", "a", "--token", "t", "--save-password"}},
		{"token without target", []string{"--token", "t"}},
		{"empty stdin password", []string{"-s", "http://x", "-u", "a", "--password-stdin"}},
		{"unknown flag", []string{"--frobnicate"}},
	} {
		if code := runLogin(tc.args); code != 2 {
			t.Errorf("%s: runLogin(%v) = %d, want 2", tc.name, tc.args, code)
		}
	}
}

// runLogin is called without args[0] ("login") here - the dispatcher strips
// the subcommand before calling it.
func TestRunLogin_EmptyArgsNeedsTarget(t *testing.T) {
	t.Setenv("ZENTAO_NO_PROFILE", "1")
	t.Setenv("ZENTAO_URL", "")
	t.Setenv("ZENTAO_ACCOUNT", "")
	t.Setenv("ZENTAO_PROFILE", "")
	t.Setenv("ZENTAO_PASSWORD", "")
	t.Setenv("ZENTAO_TOKEN", "")
	if code := runLogin(nil); code != 2 {
		t.Errorf("bare login with nothing resolved should exit 2, got %d", code)
	}
}

// loginTLSFake answers both realms over HTTPS with a self-signed (httptest)
// certificate: the REST login route, the token probe, and the classic web
// login form.
func loginTLSFake(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/api.php/v2/users/login"):
			io.WriteString(w, `{"status":"success","token":"minted"}`)
		case strings.HasSuffix(r.URL.Path, "/api.php/v2/users"):
			io.WriteString(w, `{"status":"success"}`)
		case r.URL.Path == "/index.php" && strings.Contains(r.URL.RawQuery, "m=user") && strings.Contains(r.URL.RawQuery, "f=login"):
			io.WriteString(w, `self.location='index.php';`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// A self-signed HTTPS target needs --insecure once; the profile remembers the
// choice so later commands and logins keep working without the flag.
func TestRunLogin_InsecureSelfSigned(t *testing.T) {
	srv := loginTLSFake(t)
	reset(t)
	t.Setenv("ZENTAO_NO_CACHE", "") // TestMain disables caching; this test needs it
	t.Setenv("ZENTAO_SESSION_CACHE", filepath.Join(t.TempDir(), "sessions.json"))
	t.Setenv("ZENTAO_PROFILES", filepath.Join(t.TempDir(), "profiles.json"))

	// Default verification rejects the self-signed certificate (exit 1);
	// nothing is saved on failure.
	if code := runLogin([]string{"-s", srv.URL, "-u", "admin", "-p", "pw"}); code != 1 {
		t.Fatalf("login without --insecure: code=%d, want 1", code)
	}
	if _, err := os.Stat(os.Getenv("ZENTAO_PROFILES")); err == nil {
		t.Error("no profile must be saved when login fails")
	}

	// --insecure accepts it, and the profile remembers the choice.
	if code := runLogin([]string{"-s", srv.URL, "-u", "admin", "-p", "pw", "--insecure"}); code != 0 {
		t.Fatalf("login --insecure: code=%d, want 0", code)
	}
	s := profile.Load(os.Getenv("ZENTAO_PROFILES"))
	p, err := s.Get("admin@" + srv.URL)
	if err != nil {
		t.Fatalf("profile not saved: %v", err)
	}
	if !p.Insecure {
		t.Error("profile must remember the insecure TLS preference")
	}

	// Later commands inherit the preference from the profile (newClient).
	c, err := newClient()
	if err != nil {
		t.Fatalf("newClient: %v", err)
	}
	if err := c.VerifyToken(); err != nil {
		t.Errorf("commands must inherit the profile TLS preference: %v", err)
	}

	// A later plain login inherits it too - no flag needed anymore.
	if code := runLogin([]string{"-s", srv.URL, "-u", "admin", "-p", "pw"}); code != 0 {
		t.Errorf("re-login must inherit the saved TLS preference, code=%d", code)
	}

	// The token flow honors --insecure as well.
	if code := runLogin([]string{"-s", srv.URL, "-u", "admin", "--token", "good", "--insecure"}); code != 0 {
		t.Errorf("login --token --insecure: code=%d, want 0", code)
	}

	// An explicit --insecure=false turns verification back on (login fails).
	if code := runLogin([]string{"-s", srv.URL, "-u", "admin", "-p", "pw", "--insecure=false"}); code != 1 {
		t.Errorf("login --insecure=false: code=%d, want 1", code)
	}
}
