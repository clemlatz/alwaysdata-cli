package cli

import (
	"testing"

	"alwaysdata-cli/internal/api"
)

func TestBuildUpdatePreviewShowsBeforeAndAfter(t *testing.T) {
	cur := api.Record{ID: 7, Domain: api.DomainRef(1), Type: "TXT", Name: "cli-test", Value: "x", TTL: 300, IsUserDefined: true}
	p := BuildUpdatePreview(cur, api.RecordPatch{TTL: intp(600)})

	if !p.DryRun || p.Action != "update" {
		t.Fatalf("aperçu = %+v", p)
	}
	if p.Before == nil || p.Before.TTL != 300 || p.After.TTL != 600 {
		t.Fatalf("avant/après = %+v / %+v", p.Before, p.After)
	}
	if p.After.Value != "x" || p.After.ID != 7 {
		t.Fatalf("les autres champs doivent rester: %+v", p.After)
	}
}

func TestBuildCreatePreviewHasNoBefore(t *testing.T) {
	p := BuildCreatePreview(validTXT())
	if !p.DryRun || p.Action != "create" || p.Before != nil {
		t.Fatalf("aperçu = %+v", p)
	}
	if p.After.ID != 0 || p.After.Name != "cli-test" || p.After.TTL != 300 {
		t.Fatalf("après = %+v", p.After)
	}
}
