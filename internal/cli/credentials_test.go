package cli

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"alwaysdata-cli/internal/credentials"
)

// fakeStore remplace le trousseau du système.
type fakeStore struct {
	saved *credentials.Credentials
	err   error
	loads int
}

func (s *fakeStore) Load() (credentials.Credentials, error) {
	s.loads++
	if s.err != nil {
		return credentials.Credentials{}, s.err
	}
	if s.saved == nil {
		return credentials.Credentials{}, credentials.ErrNotFound
	}
	return *s.saved, nil
}

func (s *fakeStore) Save(c credentials.Credentials) error {
	if s.err != nil {
		return s.err
	}
	s.saved = &c
	return nil
}

func (s *fakeStore) Delete() error {
	if s.err != nil {
		return s.err
	}
	s.saved = nil
	return nil
}

func savedStore() *fakeStore {
	return &fakeStore{saved: &credentials.Credentials{APIKey: "SAVED", Account: "acme"}}
}

// authUser lance `record list` et renvoie l'utilisateur Basic reçu par l'API.
func authUser(t *testing.T, env Env) string {
	t.Helper()
	var user string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, _ = r.BasicAuth()
		if r.URL.Path == "/domain/" {
			w.Write([]byte(`[{"id":2,"name":"example.org"}]`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	env.BaseURL = srv.URL
	var out, errBuf bytes.Buffer
	if code := Run([]string{"record", "list", "example.org"}, env, &out, &errBuf); code != 0 {
		t.Fatalf("code %d: %s", code, errBuf.String())
	}
	return user
}

func TestSavedKeyIsUsed(t *testing.T) {
	if got := authUser(t, Env{Store: savedStore()}); got != "SAVED account=acme" {
		t.Fatalf("auth = %q", got)
	}
}

func TestEnvKeyIgnoresSavedAccount(t *testing.T) {
	store := savedStore()
	if got := authUser(t, Env{APIKey: "ENV", Store: store}); got != "ENV" || store.loads != 0 {
		t.Fatalf("auth = %q, loads = %d", got, store.loads)
	}
}

func TestEnvAccountOverridesSaved(t *testing.T) {
	if got := authUser(t, Env{Account: "other", Store: savedStore()}); got != "SAVED account=other" {
		t.Fatalf("auth = %q", got)
	}
}

func TestEnvKeyWorksWithBrokenKeychain(t *testing.T) {
	if got := authUser(t, Env{APIKey: "ENV", Store: &fakeStore{err: errors.New("boom")}}); got != "ENV" {
		t.Fatalf("auth = %q", got)
	}
}

func runRecordList(env Env) (int, string) {
	var out, errBuf bytes.Buffer
	env.BaseURL = "http://127.0.0.1:1"
	code := Run([]string{"record", "list", "example.org"}, env, &out, &errBuf)
	return code, errBuf.String()
}

func TestNoCredentials(t *testing.T) {
	for _, env := range []Env{{}, {Store: &fakeStore{}}} {
		code, stderr := runRecordList(env)
		if code != 3 || !strings.Contains(stderr, "no API key: run `ad auth login`, or set ALWAYSDATA_API_KEY") {
			t.Fatalf("code %d: %s", code, stderr)
		}
	}
}

func TestKeychainFailure(t *testing.T) {
	code, stderr := runRecordList(Env{Store: &fakeStore{err: errors.New("boom")}})
	if code != 3 || !strings.Contains(stderr, "ALWAYSDATA_API_KEY") || !strings.Contains(stderr, "ad auth login") {
		t.Fatalf("code %d: %s", code, stderr)
	}
}
