package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListRecordsOnlyReturnsDomain(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("domain")
		// Le serveur renvoie aussi un enregistrement d'un autre domaine : il doit être écarté.
		w.Write([]byte(`[{"id":1,"domain":{"href":"/v1/domain/2/"},"type":"A","name":"a"},{"id":2,"domain":{"href":"/v1/domain/9/"},"type":"A","name":"b"}]`))
	}))
	defer srv.Close()

	recs, err := New(srv.URL, "K", "").ListRecords(2)
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery != "2" {
		t.Fatalf("paramètre domain = %q", gotQuery)
	}
	if len(recs) != 1 || recs[0].ID != 1 {
		t.Fatalf("enregistrements = %+v", recs)
	}
}

func TestGetRecordNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer srv.Close()

	_, err := New(srv.URL, "K", "").GetRecord(42)
	if apiErr, ok := err.(*Error); !ok || apiErr.Kind != KindNotFound {
		t.Fatalf("erreur = %#v", err)
	}
}

func TestCreateRecordSendsFields(t *testing.T) {
	var method, path string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			method, path = r.Method, r.URL.Path
			raw, _ := io.ReadAll(r.Body)
			json.Unmarshal(raw, &body)
			w.Header().Set("Location", "/record/77/")
			w.WriteHeader(201)
			return
		}
		w.Write([]byte(`{"id":77,"domain":{"href":"/v1/domain/2/"},"type":"TXT","name":"cli-test","value":"hello","ttl":300}`))
	}))
	defer srv.Close()

	rec, err := New(srv.URL, "K", "").CreateRecord(RecordInput{Domain: 2, Type: "TXT", Name: "cli-test", Value: "hello", TTL: 300})
	if err != nil {
		t.Fatal(err)
	}
	if method != "POST" || path != "/record/" {
		t.Fatalf("%s %s", method, path)
	}
	if body["domain"] != float64(2) || body["type"] != "TXT" || body["name"] != "cli-test" || body["value"] != "hello" || body["ttl"] != float64(300) {
		t.Fatalf("corps = %v", body)
	}
	if rec.ID != 77 {
		t.Fatalf("enregistrement relu = %+v", rec)
	}
}

func TestUpdateRecordSendsOnlySetFields(t *testing.T) {
	var method string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PATCH" {
			method = r.Method
			raw, _ := io.ReadAll(r.Body)
			json.Unmarshal(raw, &body)
			w.WriteHeader(204)
			return
		}
		w.Write([]byte(`{"id":5,"value":"nouvelle"}`))
	}))
	defer srv.Close()

	v := "nouvelle"
	rec, err := New(srv.URL, "K", "").UpdateRecord(5, RecordPatch{Value: &v})
	if err != nil {
		t.Fatal(err)
	}
	if method != "PATCH" || len(body) != 1 || body["value"] != "nouvelle" {
		t.Fatalf("%s %v", method, body)
	}
	if rec.Value != "nouvelle" {
		t.Fatalf("enregistrement relu = %+v", rec)
	}
}

func TestRecordDecodesRealAPIShape(t *testing.T) {
	raw := `{"id":1001,"domain":{"href":"/v1/domain/12345/"},"type":"MX","name":"","value":"mx2.alwaysdata.com","priority":20,"ttl":300,"href":"/v1/record/1001/","annotation":"","is_user_defined":false,"is_active":true}`
	var rec Record
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Domain.ID() != 12345 || rec.ID != 1001 || *rec.Priority != 20 {
		t.Fatalf("enregistrement = %+v", rec)
	}
	out, _ := json.Marshal(rec)
	if !strings.Contains(string(out), `"domain":{"href":"/v1/domain/12345/"}`) {
		t.Fatalf("le lien domain doit être conservé tel que l'API l'envoie: %s", out)
	}
}
