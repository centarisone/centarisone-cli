package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/centarisone/centarisone-go"
	"github.com/spf13/cobra"
)

func newTestRoot(t *testing.T) (*cobra.Command, *bytes.Buffer) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("CENTARIS_API_KEY", "")
	t.Setenv("CENTARIS_BASE_URL", "")
	t.Setenv("CENTARIS_WEBHOOK_SECRET", "")
	buf := &bytes.Buffer{}
	root := newRoot()
	root.SetOut(buf)
	root.SetErr(buf)
	return root, buf
}

func TestHelp(t *testing.T) {
	root, buf := newTestRoot(t)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "centaris") {
		t.Fatalf("help = %q", buf.String())
	}
}

func TestConfigPathUsesXDG(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	got, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "centarisone", "config.toml")
	if got != want {
		t.Fatalf("config path = %s, want %s", got, want)
	}
}

func TestConfigPathFallsBackToHomeConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "centarisone", "config.toml")
	if got != want {
		t.Fatalf("config path = %s, want %s", got, want)
	}
}

func TestLoginWritesLocalProfile(t *testing.T) {
	root, _ := newTestRoot(t)
	root.SetArgs([]string{
		"login",
		"--profile", "local",
		"--api-key", "sk_test_123",
		"--webhook-secret", "whsec_test",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}

	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 0600", info.Mode().Perm())
	}

	file, err := loadAll()
	if err != nil {
		t.Fatal(err)
	}
	got := file["local"]
	if got.APIKey != "sk_test_123" || got.WebhookSecret != "whsec_test" {
		t.Fatalf("profile = %+v", got)
	}
	if got.BaseURL != localBaseURL {
		t.Fatalf("base URL = %s, want %s", got.BaseURL, localBaseURL)
	}
}

func TestConfigSetDefaultsProductionURL(t *testing.T) {
	root, _ := newTestRoot(t)
	root.SetArgs([]string{
		"config", "set",
		"--api-key", "sk_test_123",
		"--webhook-secret", "whsec_test",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	file, err := loadAll()
	if err != nil {
		t.Fatal(err)
	}
	if file["default"].BaseURL != productionBaseURL {
		t.Fatalf("base URL = %s, want %s", file["default"].BaseURL, productionBaseURL)
	}
}

func TestExplicitBaseURLWins(t *testing.T) {
	root, _ := newTestRoot(t)
	root.SetArgs([]string{
		"login",
		"--profile", "local",
		"--api-key", "sk_test_123",
		"--webhook-secret", "whsec_test",
		"--base-url", "https://example.test",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	file, err := loadAll()
	if err != nil {
		t.Fatal(err)
	}
	if file["local"].BaseURL != "https://example.test" {
		t.Fatalf("base URL = %s", file["local"].BaseURL)
	}
}

func TestEnvOverridesProfile(t *testing.T) {
	root, _ := newTestRoot(t)
	root.SetArgs([]string{
		"login",
		"--api-key", "sk_test_file",
		"--webhook-secret", "whsec_file",
		"--base-url", "http://127.0.0.1:9",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CENTARIS_API_KEY", "sk_test_env")
	t.Setenv("CENTARIS_BASE_URL", "http://127.0.0.1:20010")
	t.Setenv("CENTARIS_WEBHOOK_SECRET", "whsec_env")

	got, err := resolve("default")
	if err != nil {
		t.Fatal(err)
	}
	if got.APIKey != "sk_test_env" || got.WebhookSecret != "whsec_env" || got.BaseURL != "http://127.0.0.1:20010" {
		t.Fatalf("resolved = %+v", got)
	}
}

func TestTriggerConstructEvent(t *testing.T) {
	secret := "whsec_test"
	var gotBody []byte
	var gotHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		gotHeader = r.Header.Get("Centaris-Signature")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		gotBody = append([]byte(nil), body...)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	root, buf := newTestRoot(t)
	t.Setenv("CENTARIS_WEBHOOK_SECRET", secret)
	root.SetArgs([]string{"trigger", "session.revoked", "--forward-to", server.URL})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "triggered session.revoked") {
		t.Fatalf("output = %q", buf.String())
	}
	if !strings.HasPrefix(gotHeader, "t=") || !strings.Contains(gotHeader, ",v1=") {
		t.Fatalf("signature = %q", gotHeader)
	}

	client := centarisone.NewClient("sk_test_123")
	event, err := client.Webhooks.ConstructEvent(gotBody, gotHeader, secret)
	if err != nil {
		t.Fatalf("ConstructEvent: %v", err)
	}
	if event.ID != fixtureEventID || event.Type != "session.revoked" {
		t.Fatalf("event = %+v", event)
	}
	if !strings.Contains(string(event.Data), `"id":"ses_01example"`) {
		t.Fatalf("data = %s", event.Data)
	}
	if !strings.Contains(string(event.Data), `"object":"session"`) {
		t.Fatalf("data = %s", event.Data)
	}
}

func TestTriggerUnknownType(t *testing.T) {
	hit := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	defer server.Close()

	root, buf := newTestRoot(t)
	t.Setenv("CENTARIS_WEBHOOK_SECRET", "whsec_test")
	root.SetArgs([]string{"trigger", "user.created", "--forward-to", server.URL})
	err := root.Execute()
	if err == nil {
		t.Fatal("want non-zero exit")
	}
	text := err.Error() + buf.String()
	if !strings.Contains(text, "session.created") || !strings.Contains(text, "session.revoked") {
		t.Fatalf("error = %s", text)
	}
	if hit {
		t.Fatal("unknown type posted a webhook")
	}
}

func TestListenAndSSOExitNonZero(t *testing.T) {
	hit := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	defer server.Close()

	root, buf := newTestRoot(t)
	root.SetArgs([]string{"listen", "--forward-to", server.URL})
	err := root.Execute()
	if err == nil {
		t.Fatal("listen exited 0")
	}
	if !strings.Contains(err.Error()+buf.String(), "no event stream") {
		t.Fatalf("listen error = %s / %s", err, buf.String())
	}

	root, buf = newTestRoot(t)
	root.SetArgs([]string{"sso", "verify-token", "eyJhbGciOiJub25lIn0.e30.sig"})
	err = root.Execute()
	if err == nil {
		t.Fatal("verify-token exited 0")
	}
	if !strings.Contains(err.Error()+buf.String(), "no SSO JWT verify") {
		t.Fatalf("sso error = %s / %s", err, buf.String())
	}
	if hit {
		t.Fatal("listen or sso opened a connection")
	}
}

func TestStatusPrintsSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/auth/session" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer sk_test_123" {
			t.Errorf("Authorization = %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"object": "session",
			"id": "ses_01example",
			"email": "user@example.com"
		}`))
	}))
	defer server.Close()

	root, buf := newTestRoot(t)
	t.Setenv("CENTARIS_API_KEY", "sk_test_123")
	t.Setenv("CENTARIS_BASE_URL", server.URL)
	root.SetArgs([]string{"status"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "ses_01example") || !strings.Contains(buf.String(), "user@example.com") {
		t.Fatalf("output = %q", buf.String())
	}
}

func TestStatusPrintsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{
			"type": "invalid_request_error",
			"code": "unauthorized",
			"message": "The bearer token is missing or not valid.",
			"param": null,
			"request_id": "req_01example"
		}`))
	}))
	defer server.Close()

	root, buf := newTestRoot(t)
	t.Setenv("CENTARIS_API_KEY", "sk_test_bad")
	t.Setenv("CENTARIS_BASE_URL", server.URL)
	root.SetArgs([]string{"status"})
	err := root.Execute()
	if err == nil {
		t.Fatal("want API error")
	}
	text := err.Error() + buf.String()
	for _, part := range []string{
		"type=invalid_request_error",
		"code=unauthorized",
		"request_id=req_01example",
		"status=401",
	} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %s in %s", part, text)
		}
	}
}
