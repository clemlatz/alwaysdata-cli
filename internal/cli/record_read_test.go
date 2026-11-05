package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"alwaysdata-cli/internal/api"
)

// fakeAPI simule l'API alwaysdata et compte les requêtes d'écriture.
type fakeAPI struct {
	srv     *httptest.Server
	mu      sync.Mutex
	writes  []string // "POST /record/", "PATCH /record/5/"
	records []api.Record
	bodies  []map[string]any
}

func newFakeAPI(t *testing.T, records []api.Record) *fakeAPI {
	t.Helper()
	f := &fakeAPI{records: records}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeAPI) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == "GET" && r.URL.Path == "/domain/":
		w.Write([]byte(`[{"id":2,"name":"example.org"}]`))
	case r.Method == "GET" && r.URL.Path == "/record/":
		json.NewEncoder(w).Encode(f.records)
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/record/"):
		for _, rec := range f.records {
			if r.URL.Path == recordPathForTest(rec.ID) {
				json.NewEncoder(w).Encode(rec)
				return
			}
		}
		w.WriteHeader(404)
	default:
		f.writes = append(f.writes, r.Method+" "+r.URL.Path)
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		if r.Method == "POST" {
			f.records = append(f.records, api.Record{ID: 99, Domain: api.DomainRef(2), Type: "TXT", Name: "cli-test", Value: "hello", TTL: 300, IsUserDefined: true})
			w.Header().Set("Location", "/record/99/")
			w.WriteHeader(201)
			return
		}
		w.WriteHeader(204)
	}
}

func recordPathForTest(id int) string {
	return "/record/" + itoa(id) + "/"
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func run(t *testing.T, f *fakeAPI, key string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	env := Env{APIKey: key, Account: "myaccount", BaseURL: f.srv.URL}
	code = Run(args, env, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

var sample = []api.Record{
	{ID: 1, Domain: api.DomainRef(2), Type: "TXT", Name: "cli-test", Value: "hello", TTL: 300, IsUserDefined: true},
	{ID: 2, Domain: api.DomainRef(2), Type: "A", Name: "www", Value: "1.2.3.4", TTL: 300, IsUserDefined: true},
	{ID: 3, Domain: api.DomainRef(2), Type: "SOA", Name: "", Value: "ns", TTL: 300, IsUserDefined: false},
}

func TestRecordListFiltersByType(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "list", "example.org", "--type", "TXT")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out, "cli-test") || strings.Contains(out, "1.2.3.4") {
		t.Fatalf("sortie:\n%s", out)
	}
}

func TestRecordShowJSON(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "show", "2", "--json")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	var rec api.Record
	if err := json.Unmarshal([]byte(out), &rec); err != nil || rec.ID != 2 {
		t.Fatalf("sortie: %v\n%s", err, out)
	}
}

func TestRecordShowNotFoundExitsFour(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "KEY", "record", "show", "404")
	if code != 4 || stderr == "" {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestMissingAPIKeyIsAuthError(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "", "record", "list", "example.org")
	if code != 3 || !strings.Contains(stderr, "ALWAYSDATA_API_KEY") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestUnknownDomainExitsFourWithJSONError(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, stderr := run(t, f, "KEY", "record", "list", "inconnu.org", "--json")
	if code != 4 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	var decoded struct{ Error struct{ Kind string } }
	if err := json.Unmarshal([]byte(stderr), &decoded); err != nil || decoded.Error.Kind != "not_found" {
		t.Fatalf("stderr non conforme: %v\n%s", err, stderr)
	}
}

func TestUsageErrorExitsTwo(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, _ := run(t, f, "KEY", "record", "list")
	if code != 2 {
		t.Fatalf("code %d", code)
	}
}

func TestRefusedKeyExitsThreeWithHint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`"Invalid token"`))
	}))
	defer srv.Close()
	var out, errBuf bytes.Buffer
	code := Run([]string{"record", "list", "example.org"}, Env{APIKey: "bad", BaseURL: srv.URL}, &out, &errBuf)
	if code != 3 || !strings.Contains(errBuf.String(), "ALWAYSDATA_ACCOUNT") {
		t.Fatalf("code %d, stderr %q", code, errBuf.String())
	}
}

func TestHelpUsesAdAsCommandName(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "list", "--help")
	if code != 0 || !strings.Contains(out, "ad record list example.org") || strings.Contains(out, "alwaysdata record") {
		t.Fatalf("code %d\n%s", code, out)
	}
}
