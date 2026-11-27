package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMailboxNeverDecodesPassword(t *testing.T) {
	var box Mailbox
	raw := `{"id":7,"domain":{"href":"/v1/domain/2/"},"name":"contact","password":"s3cret","redirect_to":null,"quota_storage":null}`
	if err := json.Unmarshal([]byte(raw), &box); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(box)
	if box.ID != 7 || box.Domain.ID() != 2 || strings.Contains(string(out), "s3cret") || strings.Contains(string(out), "password") {
		t.Fatalf("boîte = %s", out)
	}
}

func mailboxServer(t *testing.T, body *map[string]any) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/mailbox/" {
			raw, _ := io.ReadAll(r.Body)
			json.Unmarshal(raw, body)
			w.Header().Set("Location", "/v1/mailbox/77/")
			w.WriteHeader(201)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/mailbox/77/" {
			w.Write([]byte(`{"id":77,"name":"contact"}`))
			return
		}
		w.WriteHeader(404)
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "K", "")
}

func TestCreateMailboxFollowsLocation(t *testing.T) {
	var body map[string]any
	box, err := mailboxServer(t, &body).CreateMailbox(MailboxInput{Domain: 2, Name: "contact", Password: "pw"})
	if err != nil {
		t.Fatal(err)
	}
	if box.ID != 77 {
		t.Fatalf("boîte relue = %+v", box)
	}
	// Les options non demandées gardent les valeurs par défaut d'alwaysdata.
	if len(body) != 3 || body["domain"] != float64(2) || body["name"] != "contact" || body["password"] != "pw" {
		t.Fatalf("corps = %v", body)
	}
}

func TestCreateMailboxRedirectSendsLocalCopyFalse(t *testing.T) {
	var body map[string]any
	to := "a@x.fr"
	_, err := mailboxServer(t, &body).CreateMailbox(MailboxInput{Domain: 2, Name: "contact", Password: "pw", RedirectEnabled: true, RedirectTo: &to})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := body["redirect_local_copy"]; !ok || v != false || body["redirect_enabled"] != true || body["redirect_to"] != to {
		t.Fatalf("corps = %v", body)
	}
}

func TestMailboxErrorRedactsPassword(t *testing.T) {
	const password = `pa"ss<w>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Le serveur renvoie le mot de passe, brut et encodé en JSON.
		raw, _ := io.ReadAll(r.Body)
		w.WriteHeader(400)
		w.Write(raw)
		w.Write([]byte(` brut: ` + password + ` ascii: pa\"ss<w>`))
	}))
	defer srv.Close()
	client := New(srv.URL, "K", "")

	p := password
	_, createErr := client.CreateMailbox(MailboxInput{Domain: 2, Name: "c", Password: password})
	_, updateErr := client.UpdateMailbox(7, MailboxPatch{Password: &p})
	for _, err := range []error{createErr, updateErr} {
		if err == nil {
			t.Fatal("erreur attendue")
		}
		msg := err.Error()
		for _, leak := range []string{password, `pa\"ss\u003cw\u003e`, `pa\"ss<w>`} {
			if strings.Contains(msg, leak) {
				t.Fatalf("mot de passe visible (%s) : %s", leak, msg)
			}
		}
	}
}

// Certains serveurs (Python notamment) échappent tout caractère non ASCII.
func TestMailboxErrorRedactsASCIIEscapedPassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"password":["caf\u00e9\ud83d\udd11 \"x\" refused"]}`))
	}))
	defer srv.Close()
	password := "café🔑"
	_, err := New(srv.URL, "K", "").UpdateMailbox(7, MailboxPatch{Password: &password})
	if err == nil || strings.Contains(err.Error(), `caf\u00e9`) || !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("erreur = %v", err)
	}
}

// L'API réelle renvoie le quota sous la forme d'un nombre décimal.
func TestMailboxDecodesRealQuotaShape(t *testing.T) {
	var box Mailbox
	if err := json.Unmarshal([]byte(`{"id":1,"quota_enabled":true,"quota_storage":100.0}`), &box); err != nil {
		t.Fatal(err)
	}
	if box.QuotaStorage == nil || *box.QuotaStorage != 100 {
		t.Fatalf("quota = %v", box.QuotaStorage)
	}
}
