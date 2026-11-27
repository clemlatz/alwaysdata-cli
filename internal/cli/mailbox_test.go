package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// fakeMail simule les domaines et les boîtes mail, et note les écritures.
type fakeMail struct {
	srv    *httptest.Server
	writes []string
	bodies []map[string]any
	// failWith, s'il n'est pas vide, fait échouer les écritures avec ce corps.
	failWith string
}

const sampleBoxes = `[
{"id":1,"domain":{"href":"/v1/domain/2/"},"name":"contact","password":"s3cret","quota_enabled":true,"quota_storage":2000.0,"redirect_enabled":false,"redirect_to":null,"redirect_local_copy":true,"annotation":"Accueil"},
{"id":2,"domain":{"href":"/v1/domain/3/"},"name":"info","quota_enabled":false,"quota_storage":null,"redirect_enabled":true,"redirect_to":"a@x.fr b@y.fr","redirect_local_copy":true,"annotation":""}
]`

func newFakeMail(t *testing.T) *fakeMail {
	t.Helper()
	f := &fakeMail{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Servies telles quelles : réencoder changerait 2000.0 en 2000.
		var boxes []json.RawMessage
		json.Unmarshal([]byte(sampleBoxes), &boxes)
		switch {
		case r.Method == "GET" && r.URL.Path == "/domain/":
			w.Write([]byte(`[{"id":2,"name":"example.org"},{"id":3,"name":"other.net"}]`))
		case r.Method == "GET" && r.URL.Path == "/mailbox/":
			json.NewEncoder(w).Encode(boxes)
		case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/mailbox/"):
			id, _ := strconv.Atoi(strings.Trim(strings.TrimPrefix(r.URL.Path, "/mailbox/"), "/"))
			if id == 99 {
				w.Write([]byte(`{"id":99,"domain":{"href":"/v1/domain/2/"},"name":"new","password":"s3cret"}`))
				return
			}
			json.NewEncoder(w).Encode(boxes[id-1])
		default:
			f.writes = append(f.writes, r.Method+" "+r.URL.Path)
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			json.Unmarshal(raw, &body)
			f.bodies = append(f.bodies, body)
			if f.failWith != "" {
				w.WriteHeader(400)
				w.Write([]byte(f.failWith))
				return
			}
			if r.Method == "POST" {
				w.Header().Set("Location", "/v1/mailbox/99/")
				w.WriteHeader(201)
				return
			}
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeMail) run(env Env, args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	env.APIKey, env.BaseURL = "KEY", f.srv.URL
	code := Run(args, env, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestMailboxListShowsAddresses(t *testing.T) {
	code, out, stderr := newFakeMail(t).run(Env{}, "mailbox", "list")
	if code != 0 {
		t.Fatalf("code %d: %s", code, stderr)
	}
	for _, want := range []string{"contact@example.org", "info@other.net", "2000", "a@x.fr b@y.fr", "Accueil"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q absent:\n%s", want, out)
		}
	}
}

func TestMailboxListFiltersByDomain(t *testing.T) {
	code, out, _ := newFakeMail(t).run(Env{}, "mailbox", "list", "other.net")
	if code != 0 || !strings.Contains(out, "info@other.net") || strings.Contains(out, "contact") {
		t.Fatalf("code %d\n%s", code, out)
	}
}

func TestMailboxShowIgnoresCase(t *testing.T) {
	code, out, stderr := newFakeMail(t).run(Env{}, "mailbox", "show", "Contact@EXAMPLE.org")
	if code != 0 || !strings.Contains(out, "contact@example.org") || strings.Contains(out, "s3cret") {
		t.Fatalf("code %d %s\n%s", code, stderr, out)
	}
}

func TestMailboxShowJSONHasNoPassword(t *testing.T) {
	for _, args := range [][]string{{"mailbox", "show", "contact@example.org", "--json"}, {"mailbox", "list", "--json"}} {
		code, out, _ := newFakeMail(t).run(Env{}, args...)
		if code != 0 || !json.Valid([]byte(out)) || !strings.Contains(out, `"redirect_local_copy"`) || strings.Contains(out, "password") || strings.Contains(out, "s3cret") {
			t.Fatalf("code %d\n%s", code, out)
		}
	}
}

func TestMailboxShowErrors(t *testing.T) {
	for address, want := range map[string]int{
		"nobody@example.org": 4, "contact@inconnu.org": 4,
		"contact": 2, "@example.org": 2, "contact@": 2, "a@b@example.org": 2, "a b@example.org": 2, "a,b@example.org": 2,
	} {
		code, _, _ := newFakeMail(t).run(Env{}, "mailbox", "show", address)
		if code != want {
			t.Errorf("%q: code %d, attendu %d", address, code, want)
		}
	}
}
