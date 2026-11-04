package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func domainServer(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
}

func TestResolveDomainFindsByName(t *testing.T) {
	srv := domainServer(`[{"id":1,"name":"autre.fr"},{"id":2,"name":"example.org"}]`)
	defer srv.Close()

	d, err := New(srv.URL, "K", "").ResolveDomain("Example.Org")
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != 2 || d.Name != "example.org" {
		t.Fatalf("domaine = %+v", d)
	}
}

func TestResolveDomainUnknownListsAvailable(t *testing.T) {
	srv := domainServer(`[{"id":1,"name":"autre.fr"},{"id":2,"name":"example.org"}]`)
	defer srv.Close()

	_, err := New(srv.URL, "K", "").ResolveDomain("inconnu.org")
	apiErr, ok := err.(*Error)
	if !ok || apiErr.Kind != KindNotFound {
		t.Fatalf("erreur = %#v", err)
	}
	if !strings.Contains(apiErr.Message, "example.org") || !strings.Contains(apiErr.Message, "autre.fr") {
		t.Fatalf("message sans la liste des domaines: %q", apiErr.Message)
	}
}

func TestResolveDomainAmbiguous(t *testing.T) {
	srv := domainServer(`[{"id":1,"name":"example.org"},{"id":2,"name":"example.org"}]`)
	defer srv.Close()

	_, err := New(srv.URL, "K", "").ResolveDomain("example.org")
	apiErr, ok := err.(*Error)
	if !ok || apiErr.Kind != KindUsage {
		t.Fatalf("erreur = %#v", err)
	}
}
