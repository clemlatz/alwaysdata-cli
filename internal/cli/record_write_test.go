package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCreateWithoutApplyDoesNotWrite(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "create", "example.org", "--type", "TXT", "--name", "cli-test", "--value", "hello")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	if len(f.writes) != 0 {
		t.Fatalf("écritures inattendues: %v", f.writes)
	}
	if !strings.Contains(out, "--apply") || !strings.Contains(out, "hello") {
		t.Fatalf("aperçu:\n%s", out)
	}
}

func TestCreateWithApplyPosts(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "KEY", "record", "create", "example.org", "--type", "TXT", "--name", "cli-test", "--value", "hello", "--annotation", "test cli", "--apply")
	if code != 0 {
		t.Fatalf("code %d: %s", code, stderr)
	}
	if len(f.writes) != 1 || f.writes[0] != "POST /record/" {
		t.Fatalf("écritures: %v", f.writes)
	}
	body := f.bodies[0]
	if body["domain"] != float64(2) || body["type"] != "TXT" || body["name"] != "cli-test" || body["value"] != "hello" || body["ttl"] != float64(300) || body["annotation"] != "test cli" {
		t.Fatalf("corps: %v", body)
	}
}

func TestDryRunJSONShape(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "update", "1", "--ttl", "600", "--json")
	if code != 0 || len(f.writes) != 0 {
		t.Fatalf("code %d, écritures %v", code, f.writes)
	}
	var p struct {
		DryRun bool           `json:"dry_run"`
		Action string         `json:"action"`
		Before map[string]any `json:"before"`
		After  map[string]any `json:"after"`
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("sortie non JSON: %v\n%s", err, out)
	}
	if !p.DryRun || p.Action != "update" || p.Before["ttl"] != float64(300) || p.After["ttl"] != float64(600) {
		t.Fatalf("aperçu: %+v", p)
	}
}

func TestUpdateWithoutApplyDoesNotWrite(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, out, _ := run(t, f, "KEY", "record", "update", "1", "--value", "autre")
	if code != 0 || len(f.writes) != 0 || !strings.Contains(out, "--apply") {
		t.Fatalf("code %d, écritures %v\n%s", code, f.writes, out)
	}
}

func TestUpdateWithApplyPatchesOnlySetFields(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "KEY", "record", "update", "1", "--ttl", "600", "--apply")
	if code != 0 {
		t.Fatalf("code %d: %s", code, stderr)
	}
	if len(f.writes) != 1 || f.writes[0] != "PATCH /record/1/" {
		t.Fatalf("écritures: %v", f.writes)
	}
	if len(f.bodies[0]) != 1 || f.bodies[0]["ttl"] != float64(600) {
		t.Fatalf("corps: %v", f.bodies[0])
	}
}

func TestUpdateSystemRecordRefused(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "KEY", "record", "update", "3", "--ttl", "600", "--apply")
	if code != 2 || len(f.writes) != 0 || stderr == "" {
		t.Fatalf("code %d, écritures %v", code, f.writes)
	}
}

func TestUpdateWithoutFieldsIsUsageError(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, _ := run(t, f, "KEY", "record", "update", "1", "--apply")
	if code != 2 || len(f.writes) != 0 {
		t.Fatalf("code %d, écritures %v", code, f.writes)
	}
}

func TestCreateRejectsDomainSuffixWithoutCallingAPIWrite(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, stderr := run(t, f, "KEY", "record", "create", "example.org", "--type", "TXT", "--name", "www.example.org", "--value", "x", "--apply")
	if code != 2 || len(f.writes) != 0 || !strings.Contains(stderr, "example.org") {
		t.Fatalf("code %d, écritures %v, stderr %q", code, f.writes, stderr)
	}
}

func TestCreateUnknownDomainIsNotFound(t *testing.T) {
	f := newFakeAPI(t, sample)
	code, _, _ := run(t, f, "KEY", "record", "create", "inconnu.org", "--type", "TXT", "--name", "x", "--value", "y", "--apply")
	if code != 4 || len(f.writes) != 0 {
		t.Fatalf("code %d, écritures %v", code, f.writes)
	}
}
