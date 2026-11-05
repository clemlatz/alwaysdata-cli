package cli

import (
	"strings"
	"testing"

	"alwaysdata-cli/internal/api"
)

func intp(n int) *int       { return &n }
func strp(s string) *string { return &s }

func validTXT() api.RecordInput {
	return api.RecordInput{Domain: 1, Type: "TXT", Name: "cli-test", Value: "hello", TTL: 300}
}

func wantUsage(t *testing.T, err error, contains string) {
	t.Helper()
	apiErr, ok := err.(*api.Error)
	if !ok || apiErr.Kind != api.KindUsage {
		t.Fatalf("erreur d'usage attendue, reçu %#v", err)
	}
	if !strings.Contains(apiErr.Message, contains) {
		t.Fatalf("message %q sans %q", apiErr.Message, contains)
	}
}

func TestValidateCreateAcceptsValid(t *testing.T) {
	if err := ValidateCreate(validTXT(), "example.org"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCreateAcceptsEmptyName(t *testing.T) {
	in := validTXT()
	in.Name = ""
	if err := ValidateCreate(in, "example.org"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCreateRejectsDomainSuffix(t *testing.T) {
	in := validTXT()
	in.Name = "www.example.org"
	wantUsage(t, ValidateCreate(in, "example.org"), "example.org")
}

func TestValidateCreateRejectsUnknownType(t *testing.T) {
	in := validTXT()
	in.Type = "FOO"
	wantUsage(t, ValidateCreate(in, "example.org"), "FOO")
}

func TestValidateCreateRejectsBadNameCharacters(t *testing.T) {
	in := validTXT()
	in.Name = "Mon Nom"
	wantUsage(t, ValidateCreate(in, "example.org"), "name")
}

func TestValidateCreateMXNeedsPriority(t *testing.T) {
	in := validTXT()
	in.Type = "MX"
	wantUsage(t, ValidateCreate(in, "example.org"), "priority")
	in.Priority = intp(10)
	if err := ValidateCreate(in, "example.org"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCreateRejectsPriorityOnA(t *testing.T) {
	in := validTXT()
	in.Type = "A"
	in.Priority = intp(10)
	wantUsage(t, ValidateCreate(in, "example.org"), "priority")
}

func TestValidateCreateRejectsBadTTLAndEmptyValue(t *testing.T) {
	in := validTXT()
	in.TTL = 0
	wantUsage(t, ValidateCreate(in, "example.org"), "ttl")
	in = validTXT()
	in.Value = ""
	wantUsage(t, ValidateCreate(in, "example.org"), "value")
}

func TestValidatePatchRejectsEmpty(t *testing.T) {
	cur := api.Record{ID: 1, Type: "TXT", IsUserDefined: true}
	wantUsage(t, ValidatePatch(api.RecordPatch{}, cur), "rien à modifier")
}

func TestValidatePatchRejectsSystemRecord(t *testing.T) {
	cur := api.Record{ID: 1, Type: "SOA", IsUserDefined: false}
	wantUsage(t, ValidatePatch(api.RecordPatch{TTL: intp(600)}, cur), "système")
}

func TestValidatePatchRejectsPriorityOnA(t *testing.T) {
	cur := api.Record{ID: 1, Type: "A", IsUserDefined: true}
	wantUsage(t, ValidatePatch(api.RecordPatch{Priority: intp(5)}, cur), "priority")
}

func TestValidatePatchRejectsBadTTL(t *testing.T) {
	cur := api.Record{ID: 1, Type: "A", IsUserDefined: true}
	wantUsage(t, ValidatePatch(api.RecordPatch{TTL: intp(0)}, cur), "ttl")
}

func TestValidateCreateRejectsDomainSuffixWithTrailingDot(t *testing.T) {
	in := validTXT()
	in.Name = "www.example.org."
	wantUsage(t, ValidateCreate(in, "example.org"), "example.org")
}
