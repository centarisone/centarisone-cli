package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

const (
	testProject  = "1234567890123456"
	testClientID = testProject + "-abcdefghijklmnopqrstuvwxyz012345.apps.example.test"
	testSecret   = "secret-of-the-test-account"
)

func newTestRoot(t *testing.T) (*cobra.Command, *bytes.Buffer) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, name := range []string{issuerVariable, clientIDVariable, clientSecretVariable} {
		t.Setenv(name, "")
	}
	buf := &bytes.Buffer{}
	root := newRoot()
	root.SetIn(strings.NewReader(""))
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
	if !strings.Contains(buf.String(), "centarisone [command]") {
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

func run(t *testing.T, root *cobra.Command, args ...string) error {
	t.Helper()
	root.SetArgs(args)
	return root.Execute()
}

func storedProfile(t *testing.T, name string) profile {
	t.Helper()
	file, err := loadAll()
	if err != nil {
		t.Fatal(err)
	}
	return file[name]
}

func writeConfig(t *testing.T, body string) {
	t.Helper()
	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoginStoresThePipedSecret(t *testing.T) {
	root, buf := newTestRoot(t)
	root.SetIn(strings.NewReader(testSecret + "\n"))
	if err := run(t, root, "login", "--profile", "local", "--client-id", testClientID); err != nil {
		t.Fatal(err)
	}
	if got := storedProfile(t, "local"); got != (profile{Issuer: localIssuer, ClientID: testClientID, ClientSecret: testSecret}) {
		t.Fatalf("profile = %+v", got)
	}
	path, _ := configPath()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 0600", info.Mode().Perm())
	}
	if strings.Contains(buf.String(), testSecret) {
		t.Fatal("login prints the secret")
	}
}

func TestLoginTakesTheSecretFromTheEnvironment(t *testing.T) {
	root, _ := newTestRoot(t)
	t.Setenv(clientSecretVariable, testSecret)
	if err := run(t, root, "login", "--issuer", "https://auth.example.test", "--client-id", testClientID); err != nil {
		t.Fatal(err)
	}
	if got := storedProfile(t, "default"); got.ClientSecret != testSecret || got.Issuer != "https://auth.example.test" {
		t.Fatalf("profile = %+v", got)
	}
}

func TestLoginRefusesTwoDifferentSecrets(t *testing.T) {
	root, buf := newTestRoot(t)
	t.Setenv(clientSecretVariable, "secret-of-another-instance")
	root.SetIn(strings.NewReader(testSecret))
	err := run(t, root, "login", "--issuer", "https://auth.example.test", "--client-id", testClientID)
	if err == nil || !strings.Contains(err.Error(), "different secrets") || strings.Contains(err.Error()+buf.String(), testSecret) {
		t.Fatalf("error = %v", err)
	}
	if storedProfile(t, "default") != (profile{}) {
		t.Fatal("a profile was saved")
	}
}

func TestLoginRefusesWhatCannotWork(t *testing.T) {
	good := []string{"--issuer", "https://auth.example.test", "--client-id", testClientID}
	for name, test := range map[string]struct {
		args  []string
		input string
		want  string
	}{
		"no secret":      {good, "", "client secret is missing"},
		"long input":     {good, strings.Repeat("s", maxSecret+1), "too long"},
		"no issuer":      {good[2:], testSecret, "--issuer is missing"},
		"plain http":     {[]string{"--issuer", "http://auth.example.test", "--client-id", testClientID}, testSecret, "issuer"},
		"no client ID":   {good[:2], testSecret, "client-id"},
		"wrong ID":       {[]string{"--issuer", "https://auth.example.test", "--client-id", "shop"}, testSecret, "16-digit project number"},
		"secret as flag": {append([]string{"--client-secret", testSecret}, good...), "", "unknown flag"},
	} {
		root, buf := newTestRoot(t)
		root.SetIn(strings.NewReader(test.input))
		err := run(t, root, append([]string{"login"}, test.args...)...)
		if err == nil || !strings.Contains(err.Error(), test.want) || strings.Contains(err.Error()+buf.String(), testSecret) {
			t.Errorf("%s: %v", name, err)
		}
		if storedProfile(t, "default") != (profile{}) {
			t.Errorf("%s: a profile was saved", name)
		}
	}
}

func TestLoginKeepsOtherProfiles(t *testing.T) {
	root, _ := newTestRoot(t)
	writeConfig(t, "[default]\napi_key = 'old'\nbase_url = 'https://api.example.test'\n[other]\napi_key = 'other'\n")
	root.SetIn(strings.NewReader(testSecret))
	if err := run(t, root, "login", "--issuer", "https://auth.example.test", "--client-id", testClientID); err != nil {
		t.Fatal(err)
	}
	if storedProfile(t, "default").APIKey != "" || storedProfile(t, "other").APIKey != "other" {
		t.Fatal("login must drop the old key of its own profile only")
	}
}

func TestResolveNeverMixesEnvironmentAndProfile(t *testing.T) {
	newTestRoot(t)
	writeConfig(t, fmt.Sprintf("[default]\nissuer = 'https://auth.example.test'\nclient_id = %q\nclient_secret = %q\n", testClientID, testSecret))
	if got, err := resolve("default"); err != nil || got.ClientSecret != testSecret {
		t.Fatalf("profile = %+v, %v", got, err)
	}
	t.Setenv(issuerVariable, "https://other.example.test")
	if got, err := resolve("default"); err == nil || got != (profile{}) {
		t.Fatalf("an issuer alone gave %+v", got)
	}
	t.Setenv(clientIDVariable, testClientID)
	t.Setenv(clientSecretVariable, "from-the-environment")
	if got, err := resolve("default"); err != nil || got.ClientSecret != "from-the-environment" || got.Issuer != "https://other.example.test" {
		t.Fatalf("environment = %+v, %v", got, err)
	}
}

func TestStatusSaysWhatToDoWithoutASignIn(t *testing.T) {
	root, _ := newTestRoot(t)
	if err := run(t, root, "status"); err == nil || !strings.Contains(err.Error(), "centarisone login") {
		t.Fatalf("error = %v", err)
	}
	writeConfig(t, "[default]\napi_key = 'sk_test_old'\n")
	if err := run(t, root, "status"); err == nil || !strings.Contains(err.Error(), "no longer uses") || strings.Contains(err.Error(), "sk_test_old") {
		t.Fatalf("error = %v", err)
	}
}

type standInIssuer struct {
	*httptest.Server
	refusal string
	token   string
}

func newStandInIssuer(t *testing.T) *standInIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	issuer := &standInIssuer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer": issuer.URL, "authorization_endpoint": issuer.URL + "/authorize",
			"token_endpoint": issuer.URL + "/token", "jwks_uri": issuer.URL + "/keys",
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": "k1",
			"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		id, secret, _ := r.BasicAuth()
		id, _ = url.QueryUnescape(id)
		refusal := issuer.refusal
		if id != testClientID || secret != testSecret || r.PostFormValue("grant_type") != "client_credentials" {
			refusal = "invalid_client"
		}
		if refusal != "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":%q,"error_description":%q}`, refusal, secret)
			return
		}
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "at+jwt", "kid": "k1"})
		claims, _ := json.Marshal(map[string]any{
			"iss": issuer.URL, "sub": id, "aud": testProject, "client_id": id, "jti": "t1", "sid": "s1", "scope": "",
			"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "roles": []string{}, "permissions": []string{},
		})
		signed := encode(header) + "." + encode(claims)
		digest := sha256.Sum256([]byte(signed))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		issuer.token = signed + "." + encode(signature)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": issuer.token, "token_type": "Bearer", "expires_in": 3600})
	})
	issuer.Server = httptest.NewServer(mux)
	t.Cleanup(issuer.Close)
	return issuer
}

func TestLoginThenStatus(t *testing.T) {
	issuer := newStandInIssuer(t)
	root, buf := newTestRoot(t)
	root.SetIn(strings.NewReader(testSecret))
	if err := run(t, root, "login", "--issuer", issuer.URL, "--client-id", testClientID); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := run(t, root, "status"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "client_id="+testClientID+"\nproject_number="+testProject+"\nexpires_at=20") {
		t.Fatalf("output = %q", buf.String())
	}
	if issuer.token == "" || strings.Contains(buf.String(), issuer.token) || strings.Contains(buf.String(), testSecret) {
		t.Fatal("status shows a secret or got no token")
	}
}

func TestStatusWhenTheSignInIsRefused(t *testing.T) {
	issuer := newStandInIssuer(t)
	for name, test := range map[string]struct{ secret, refusal, want string }{
		"wrong secret":           {"another-secret", "", "refused the client ID or secret"},
		"service account is off": {testSecret, "unauthorized_client", "unauthorized_client"},
	} {
		root, buf := newTestRoot(t)
		issuer.refusal = test.refusal
		t.Setenv(issuerVariable, issuer.URL)
		t.Setenv(clientIDVariable, testClientID)
		t.Setenv(clientSecretVariable, test.secret)
		err := run(t, root, "status")
		if err == nil || !strings.Contains(err.Error(), test.want) || strings.Contains(err.Error()+buf.String(), test.secret) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCommandsWithoutAServerSideAreGone(t *testing.T) {
	for _, name := range []string{"trigger", "listen", "sso", "config"} {
		root, _ := newTestRoot(t)
		if err := run(t, root, name); err == nil || !strings.Contains(err.Error(), "unknown command") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
