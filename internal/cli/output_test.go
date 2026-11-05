package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"alwaysdata-cli/internal/api"
)

func sampleRecords() []api.Record {
	return []api.Record{
		{ID: 1, Domain: api.DomainRef(2), Type: "TXT", Name: "cli-test", Value: "hello", TTL: 300, Annotation: "test cli", IsUserDefined: true},
		{ID: 2, Domain: api.DomainRef(2), Type: "MX", Name: "", Value: "mail.example.org.", Priority: intp(10), TTL: 600, IsUserDefined: true},
	}
}

func TestRenderRecordsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderRecords(&buf, sampleRecords(), false); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"ID", "TYPE", "NAME", "VALUE", "TTL", "PRIORITY", "ANNOTATION", "cli-test", "hello", "mail.example.org.", "@"} {
		if !strings.Contains(out, want) {
			t.Fatalf("tableau sans %q:\n%s", want, out)
		}
	}
}

func TestRenderRecordsJSONIsPureJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderRecords(&buf, sampleRecords(), true); err != nil {
		t.Fatal(err)
	}
	var decoded []api.Record
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("sortie non JSON: %v\n%s", err, buf.String())
	}
	if len(decoded) != 2 || decoded[0].Value != "hello" {
		t.Fatalf("décodé = %+v", decoded)
	}
}

func TestRenderRecordsEmptyJSONIsArray(t *testing.T) {
	var buf bytes.Buffer
	RenderRecords(&buf, nil, true)
	if strings.TrimSpace(buf.String()) != "[]" {
		t.Fatalf("sortie = %q", buf.String())
	}
}

func TestRenderErrorJSON(t *testing.T) {
	var buf bytes.Buffer
	RenderError(&buf, &api.Error{Kind: api.KindNotFound, Message: "absent"}, true)
	var decoded struct {
		Error struct{ Kind, Message string }
	}
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("sortie non JSON: %v\n%s", err, buf.String())
	}
	if decoded.Error.Kind != "not_found" || decoded.Error.Message != "absent" {
		t.Fatalf("erreur = %+v", decoded)
	}
}
