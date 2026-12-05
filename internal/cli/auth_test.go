package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"alwaysdata-cli/internal/credentials"
)

// authServer répond status à toute requête et note l'utilisateur Basic reçu.
type authServer struct {
	url  string
	user string
}

func newAuthServer(t *testing.T, status int) *authServer {
	t.Helper()
	s := &authServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.user, _, _ = r.BasicAuth()
		w.WriteHeader(status)
		if status == 200 {
			w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

func runAuth(env Env, args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := Run(append([]string{"auth"}, args...), env, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

// loginEnv simule une saisie de la clé KEY1 et du compte « typed ».
func loginEnv(url string, store *fakeStore) Env {
	return Env{
		BaseURL:       url,
		Store:         store,
		ReadAPIKey:    func() (string, error) { return "KEY1", nil },
		PromptAccount: func() (string, error) { return "typed", nil },
	}
}

func TestLoginSavesCheckedKey(t *testing.T) {
	srv, store := newAuthServer(t, 200), &fakeStore{}
	code, out, stderr := runAuth(loginEnv(srv.url, store), "login", "--account", "acme")
	if code != 0 {
		t.Fatalf("code %d: %s", code, stderr)
	}
	if store.saved == nil || *store.saved != (credentials.Credentials{APIKey: "KEY1", Account: "acme"}) {
		t.Fatalf("saved = %+v", store.saved)
	}
	if srv.user != "KEY1 account=acme" || !strings.Contains(out, "Key saved to the system keychain.") || strings.Contains(out+stderr, "KEY1") {
		t.Fatalf("auth = %q, out = %s%s", srv.user, out, stderr)
	}
}

func TestLoginPromptsAccount(t *testing.T) {
	store := &fakeStore{}
	code, _, stderr := runAuth(loginEnv(newAuthServer(t, 200).url, store), "login")
	if code != 0 || store.saved == nil || store.saved.Account != "typed" {
		t.Fatalf("code %d, saved = %+v: %s", code, store.saved, stderr)
	}
}

func TestLoginAccountFlagSkipsPrompt(t *testing.T) {
	for _, account := range []string{"acme", ""} {
		store := &fakeStore{}
		env := loginEnv(newAuthServer(t, 200).url, store)
		env.PromptAccount = func() (string, error) { t.Fatal("compte demandé"); return "", nil }
		code, _, stderr := runAuth(env, "login", "--account", account)
		if code != 0 || store.saved == nil || store.saved.Account != account {
			t.Fatalf("code %d, saved = %+v: %s", code, store.saved, stderr)
		}
	}
}

func TestLoginRefusedKeyNotSaved(t *testing.T) {
	store := savedStore()
	code, _, stderr := runAuth(loginEnv(newAuthServer(t, 401).url, store), "login")
	if code != 3 || store.saved.APIKey != "SAVED" {
		t.Fatalf("code %d, saved = %+v: %s", code, store.saved, stderr)
	}
}

func TestLoginOfflineNotSaved(t *testing.T) {
	store := &fakeStore{}
	code, _, stderr := runAuth(loginEnv("http://127.0.0.1:1", store), "login")
	if code != 1 || store.saved != nil {
		t.Fatalf("code %d, saved = %+v: %s", code, store.saved, stderr)
	}
}

func TestLoginIgnoresEnvironment(t *testing.T) {
	srv, store := newAuthServer(t, 200), &fakeStore{}
	env := loginEnv(srv.url, store)
	env.APIKey, env.Account = "ENV", "envaccount"
	code, out, stderr := runAuth(env, "login", "--account", "")
	if code != 0 || srv.user != "KEY1" || *store.saved != (credentials.Credentials{APIKey: "KEY1"}) {
		t.Fatalf("code %d, auth = %q: %s", code, srv.user, stderr)
	}
	if !strings.Contains(out, "Note: ALWAYSDATA_API_KEY is set and takes precedence over the saved key.") {
		t.Fatalf("out = %s", out)
	}
}

func TestLoginStoreFailure(t *testing.T) {
	for _, env := range []Env{loginEnv(newAuthServer(t, 200).url, &fakeStore{err: errors.New("boom")}), {}} {
		if code, _, stderr := runAuth(env, "login"); code != 3 || !strings.Contains(stderr, "ALWAYSDATA_API_KEY") {
			t.Fatalf("code %d: %s", code, stderr)
		}
	}
}

func TestLoginNeverEchoesArguments(t *testing.T) {
	cases := [][]string{
		{"login", "SECRET"}, {"login", "-kSECRET"}, {"login", "--key=SECRET"}, {"login", "--json=SECRET"},
		{"status", "SECRET"}, {"logout", "SECRET"}, {"-kSECRET"}, {"SECRET"}, {"logn", "SECRET"},
	}
	for _, args := range cases {
		code, out, stderr := runAuth(loginEnv("http://127.0.0.1:1", &fakeStore{}), args...)
		if code != 2 || strings.Contains(out+stderr, "SECRET") {
			t.Errorf("%v: code %d: %s%s", args, code, out, stderr)
		}
	}
}

// checkStatus vérifie le code de sortie et les lignes affichées par `auth status`.
func checkStatus(t *testing.T, env Env, wantCode int, source, account, key string) {
	t.Helper()
	code, out, stderr := runAuth(env, "status")
	got := strings.Join(strings.Fields(out), " ")
	want := "Source " + source + " Account " + account + " Key " + key
	if code != wantCode || got != want || strings.Contains(out+stderr, "SAVED") {
		t.Fatalf("code %d, %q, want %d, %q: %s", code, got, wantCode, want, stderr)
	}
}

func TestStatusKeychain(t *testing.T) {
	checkStatus(t, Env{BaseURL: newAuthServer(t, 200).url, Store: savedStore()}, 0, "keychain", "acme", "accepted")
}

func TestStatusEnvironment(t *testing.T) {
	checkStatus(t, Env{BaseURL: newAuthServer(t, 200).url, APIKey: "ENV", Store: savedStore()}, 0, "environment", "-", "accepted")
}

func TestStatusNone(t *testing.T) {
	checkStatus(t, Env{Store: &fakeStore{}}, 3, "none", "-", "-")
}

func TestStatusRefused(t *testing.T) {
	checkStatus(t, Env{BaseURL: newAuthServer(t, 401).url, Store: savedStore()}, 3, "keychain", "acme", "refused")
}

func TestStatusOffline(t *testing.T) {
	checkStatus(t, Env{BaseURL: "http://127.0.0.1:1", Store: savedStore()}, 1, "keychain", "acme", "not checked")
}

func TestStatusJSON(t *testing.T) {
	cases := []struct {
		url   string
		valid any
	}{{newAuthServer(t, 200).url, true}, {newAuthServer(t, 401).url, false}, {"http://127.0.0.1:1", nil}}
	for _, c := range cases {
		_, out, _ := runAuth(Env{BaseURL: c.url, Store: savedStore()}, "status", "--json")
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		valid, present := got["valid"]
		if len(got) != 3 || got["source"] != "keychain" || got["account"] != "acme" || !present || valid != c.valid {
			t.Fatalf("got %v, want valid %v", got, c.valid)
		}
	}
}

func TestLogout(t *testing.T) {
	store := savedStore()
	for range 2 {
		code, out, stderr := runAuth(Env{Store: store}, "logout")
		if code != 0 || store.saved != nil || out != "Saved key removed.\n" {
			t.Fatalf("code %d: %s%s", code, out, stderr)
		}
	}
	_, out, _ := runAuth(Env{Store: store, APIKey: "ENV"}, "logout")
	if !strings.Contains(out, "Note: ALWAYSDATA_API_KEY is still set and will be used.") {
		t.Fatalf("out = %s", out)
	}
	if code, _, stderr := runAuth(Env{Store: &fakeStore{err: errors.New("boom")}}, "logout"); code != 3 {
		t.Fatalf("code %d: %s", code, stderr)
	}
}

func TestStatusUnreadableKeychain(t *testing.T) {
	checkStatus(t, Env{Store: &fakeStore{err: errors.New("boom")}}, 3, "keychain", "-", "-")
}

func TestAuthAloneShowsHelp(t *testing.T) {
	code, out, stderr := runAuth(Env{})
	if code != 0 || !strings.Contains(out, "login") {
		t.Fatalf("code %d: %s%s", code, out, stderr)
	}
}

func TestAuthJSONReportsEnvironmentOverride(t *testing.T) {
	url := newAuthServer(t, 200).url
	for _, envKey := range []string{"", "ENV"} {
		for _, command := range []string{"login", "logout"} {
			env := loginEnv(url, &fakeStore{})
			env.APIKey = envKey
			_, out, stderr := runAuth(env, command, "--json")
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("%v: %s%s", err, out, stderr)
			}
			if got["environment_overrides"] != (envKey != "") {
				t.Errorf("%s avec %q: %v", command, envKey, got)
			}
		}
	}
}

func TestLogoutWithoutKeychain(t *testing.T) {
	missing := &fakeStore{err: fmt.Errorf("%w: boom", credentials.ErrNoKeychain)}
	for _, env := range []Env{{Store: missing}, {}} {
		code, out, stderr := runAuth(env, "logout")
		if code != 0 || out != "No system keychain is reachable from this session: nothing was removed.\n" {
			t.Fatalf("code %d: %s%s", code, out, stderr)
		}
		_, out, _ = runAuth(env, "logout", "--json")
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil || got["removed"] != false {
			t.Fatalf("out = %s (%v)", out, err)
		}
	}
}
