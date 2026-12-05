package api

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func decodeBasic(t *testing.T, header string) string {
	t.Helper()
	raw := strings.TrimPrefix(header, "Basic ")
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("en-tête Authorization illisible: %v", err)
	}
	return string(decoded)
}

func TestDoSendsBasicAuthWithAccount(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = decodeBasic(t, r.Header.Get("Authorization"))
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "KEY", "ACC")
	if err := c.Do("GET", "/x/", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got != "KEY account=ACC:" {
		t.Fatalf("auth = %q", got)
	}
}

func TestDoOmitsAccountWhenEmpty(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = decodeBasic(t, r.Header.Get("Authorization"))
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "KEY", "")
	if err := c.Do("GET", "/x/", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got != "KEY:" {
		t.Fatalf("auth = %q", got)
	}
}

func TestDoMapsStatusToKind(t *testing.T) {
	cases := map[int]ErrorKind{
		401: KindAuth, 403: KindAuth, 404: KindNotFound, 400: KindAPI, 500: KindAPI,
	}
	for status, want := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			w.Write([]byte(`{"detail":"boom"}`))
		}))
		err := New(srv.URL, "K", "").Do("GET", "/x/", nil, nil, nil)
		srv.Close()
		apiErr, ok := err.(*Error)
		if !ok {
			t.Fatalf("status %d: erreur de type %T", status, err)
		}
		if apiErr.Kind != want || apiErr.Status != status {
			t.Fatalf("status %d: kind=%v status=%d", status, apiErr.Kind, apiErr.Status)
		}
		if !strings.Contains(apiErr.Message, "boom") {
			t.Fatalf("message sans le corps: %q", apiErr.Message)
		}
	}
}

func TestExitCodes(t *testing.T) {
	cases := map[ErrorKind]int{KindAPI: 1, KindUsage: 2, KindAuth: 3, KindNotFound: 4}
	for kind, want := range cases {
		if got := (&Error{Kind: kind}).ExitCode(); got != want {
			t.Fatalf("kind %v: exit %d, attendu %d", kind, got, want)
		}
	}
}

func TestDoDecodesJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"example.org"}`))
	}))
	defer srv.Close()

	var out struct{ Name string }
	if err := New(srv.URL, "K", "").Do("GET", "/x/", nil, nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.Name != "example.org" {
		t.Fatalf("name = %q", out.Name)
	}
}

func TestNewClientHasTimeout(t *testing.T) {
	if New("http://x", "K", "").http.Timeout <= 0 {
		t.Fatal("le client HTTP doit avoir un délai maximal")
	}
}

func TestAuthErrorMentionsEnvironmentVariables(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`"Invalid token"`))
	}))
	defer srv.Close()

	err := New(srv.URL, "K", "").Do("GET", "/x/", nil, nil, nil)
	apiErr, ok := err.(*Error)
	if !ok || apiErr.Kind != KindAuth {
		t.Fatalf("erreur = %#v", err)
	}
	for _, want := range []string{"ALWAYSDATA_API_KEY", "ALWAYSDATA_ACCOUNT"} {
		if !strings.Contains(apiErr.Message, want) {
			t.Fatalf("message sans %s: %q", want, apiErr.Message)
		}
	}
}

func TestErrorRedactsAPIKey(t *testing.T) {
	const key = `k3y"<x>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`bad token k3y"<x> {"token":"k3y\"\u003cx\u003e","other":"k3y\"<x>"}`))
	}))
	defer srv.Close()

	err := New(srv.URL, key, "").Do("GET", "/x/", nil, nil, nil)
	if err == nil {
		t.Fatal("erreur attendue")
	}
	msg := err.Error()
	for _, form := range []string{key, `k3y\"\u003cx\u003e`, `k3y\"<x>`} {
		if strings.Contains(msg, form) {
			t.Fatalf("clé présente (%s): %s", form, msg)
		}
	}
	if !strings.Contains(msg, "[redacted]") {
		t.Fatalf("message = %s", msg)
	}
}

func TestAuthErrorMentionsLogin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
	}))
	defer srv.Close()

	// Une clé qui figure dans le texte fixe ne doit pas l'abîmer.
	err := New(srv.URL, "API", "").Do("GET", "/x/", nil, nil, nil)
	if err == nil {
		t.Fatal("erreur attendue")
	}
	for _, want := range []string{"ad auth login", "ALWAYSDATA_API_KEY", "ALWAYSDATA_ACCOUNT"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%q absent: %s", want, err)
		}
	}
}
