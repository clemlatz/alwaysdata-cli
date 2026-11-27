package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const testPassword = "Tr0ub4dor-secret"

// passwordEnv fournit un mot de passe et compte les demandes.
func passwordEnv(asked *int) Env {
	return Env{ReadPassword: func() (string, error) {
		*asked++
		return testPassword, nil
	}}
}

func assertBody(t *testing.T, f *fakeMail, write, want string) {
	t.Helper()
	if len(f.writes) != 1 || f.writes[0] != write {
		t.Fatalf("écritures: %v", f.writes)
	}
	var expected map[string]any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.bodies[0], expected) {
		t.Fatalf("corps: %v\nattendu: %v", f.bodies[0], expected)
	}
}

func TestMailboxPreviewNeitherWritesNorAsksPassword(t *testing.T) {
	for _, args := range [][]string{
		{"mailbox", "create", "new@example.org", "--quota", "500"},
		{"mailbox", "update", "contact@example.org", "--password"},
	} {
		f, asked := newFakeMail(t), 0
		code, out, stderr := f.run(passwordEnv(&asked), args...)
		if code != 0 || len(f.writes) != 0 || asked != 0 {
			t.Fatalf("code %d, écritures %v, demandes %d: %s", code, f.writes, asked, stderr)
		}
		if !strings.Contains(out, "--apply") || !strings.Contains(out, "Password") || strings.Contains(out, "s3cret") {
			t.Fatalf("aperçu:\n%s", out)
		}
	}
}

func TestMailboxCreateApplyPosts(t *testing.T) {
	f, asked := newFakeMail(t), 0
	code, out, stderr := f.run(passwordEnv(&asked), "mailbox", "create", "new@example.org", "--quota", "500", "--note", "Test",
		"--redirect-to", "a@x.fr, b@y.fr", "--redirect-to", "c@z.fr", "--apply")
	if code != 0 || asked != 1 {
		t.Fatalf("code %d, demandes %d: %s", code, asked, stderr)
	}
	assertBody(t, f, "POST /mailbox/", `{"domain":2,"name":"new","password":"`+testPassword+`","quota_enabled":true,"quota_storage":500,
		"annotation":"Test","redirect_enabled":true,"redirect_to":"a@x.fr b@y.fr c@z.fr","redirect_local_copy":false}`)
	if strings.Contains(out+stderr, testPassword) || strings.Contains(out, "s3cret") || !strings.Contains(out, "new@example.org") {
		t.Fatalf("sortie:\n%s%s", out, stderr)
	}
}

func TestMailboxUpdatePatchesOnlySetFields(t *testing.T) {
	for _, c := range []struct {
		address string
		flags   []string
		write   string
		body    string
		asked   int
	}{
		{"contact@example.org", []string{"--password"}, "PATCH /mailbox/1/", `{"password":"` + testPassword + `"}`, 1},
		{"contact@example.org", []string{"--quota", "10"}, "PATCH /mailbox/1/", `{"quota_enabled":true,"quota_storage":10}`, 0},
		{"contact@example.org", []string{"--no-quota"}, "PATCH /mailbox/1/", `{"quota_enabled":false}`, 0},
		{"contact@example.org", []string{"--note", ""}, "PATCH /mailbox/1/", `{"annotation":""}`, 0},
		// La boîte 1 garde un redirect_local_copy:true alors que la redirection est coupée.
		{"contact@example.org", []string{"--redirect-to", "a@x.fr"}, "PATCH /mailbox/1/", `{"redirect_enabled":true,"redirect_to":"a@x.fr","redirect_local_copy":false}`, 0},
		{"contact@example.org", []string{"--redirect-to", "a@x.fr", "--keep-copy"}, "PATCH /mailbox/1/", `{"redirect_enabled":true,"redirect_to":"a@x.fr","redirect_local_copy":true}`, 0},
		// La redirection de la boîte 2 est active : la copie ne change que sur demande.
		{"info@other.net", []string{"--redirect-to", "c@z.fr"}, "PATCH /mailbox/2/", `{"redirect_enabled":true,"redirect_to":"c@z.fr"}`, 0},
		{"info@other.net", []string{"--no-keep-copy"}, "PATCH /mailbox/2/", `{"redirect_local_copy":false}`, 0},
		{"info@other.net", []string{"--no-redirect"}, "PATCH /mailbox/2/", `{"redirect_enabled":false}`, 0},
	} {
		f, asked := newFakeMail(t), 0
		args := append(append([]string{"mailbox", "update", c.address}, c.flags...), "--apply")
		code, out, stderr := f.run(passwordEnv(&asked), args...)
		if code != 0 || asked != c.asked {
			t.Fatalf("%v: code %d, demandes %d: %s", c.flags, code, asked, stderr)
		}
		assertBody(t, f, c.write, c.body)
		if strings.Contains(out+stderr, testPassword) {
			t.Fatalf("mot de passe visible:\n%s%s", out, stderr)
		}
	}
}

func TestMailboxInvalidWritesAreUsageErrors(t *testing.T) {
	create := []string{"mailbox", "create", "new@example.org"}
	update := []string{"mailbox", "update", "contact@example.org"}
	active := []string{"mailbox", "update", "info@other.net"}
	with := func(base []string, flags ...string) []string { return append(append([]string{}, base...), flags...) }
	for _, args := range [][]string{
		with(create, "--quota", "0"),
		with(create, "--quota", "-1"),
		with(create, "--keep-copy"),
		with(create, "--redirect-to", ""),
		with(create, "--redirect-to", "pas-une-adresse"),
		with(create, "--password", testPassword),
		{"mailbox", "create", "CONTACT@example.org"},
		with(update),
		with(update, "--password=false"),
		with(update, "--quota", "0"),
		with(update, "--quota", "5", "--no-quota"),
		with(update, "--keep-copy"),
		with(update, "--no-keep-copy"),
		with(update, "--redirect-to", ""),
		with(active, "--redirect-to", "a@x.fr", "--no-redirect"),
		with(active, "--keep-copy", "--no-keep-copy"),
		with(active, "--no-redirect", "--keep-copy"),
		with(active, "--no-redirect", "--no-keep-copy"),
	} {
		f, asked := newFakeMail(t), 0
		code, _, stderr := f.run(passwordEnv(&asked), with(args, "--apply")...)
		if code != 2 || len(f.writes) != 0 || asked != 0 {
			t.Errorf("%v: code %d, écritures %v, demandes %d: %s", args, code, f.writes, asked, stderr)
		}
	}
}

func TestMailboxPasswordNotAValueOnUpdate(t *testing.T) {
	f, asked := newFakeMail(t), 0
	code, out, stderr := f.run(passwordEnv(&asked), "mailbox", "update", "contact@example.org", "--password", testPassword, "--apply")
	if code != 2 || len(f.writes) != 0 || strings.Contains(out+stderr, testPassword) {
		t.Fatalf("code %d, écritures %v: %s", code, f.writes, stderr)
	}
}

func TestMailboxWarnsWhenNoCopyIsKept(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		args := []string{"mailbox", "update", "contact@example.org", "--redirect-to", "a@x.fr"}
		if asJSON {
			args = append(args, "--json")
		}
		_, out, _ := newFakeMail(t).run(Env{}, args...)
		if !strings.Contains(out, "no copy of incoming mail") {
			t.Fatalf("avertissement absent:\n%s", out)
		}
	}
	_, out, _ := newFakeMail(t).run(Env{}, "mailbox", "update", "contact@example.org", "--redirect-to", "a@x.fr", "--keep-copy")
	if strings.Contains(out, "no copy of incoming mail") {
		t.Fatalf("avertissement injustifié:\n%s", out)
	}
}

func TestMailboxPreviewJSONShape(t *testing.T) {
	_, out, _ := newFakeMail(t).run(Env{}, "mailbox", "update", "contact@example.org", "--password", "--quota", "10", "--json")
	var p struct {
		DryRun         bool           `json:"dry_run"`
		Action         string         `json:"action"`
		Address        string         `json:"address"`
		Before         map[string]any `json:"before"`
		After          map[string]any `json:"after"`
		PasswordChange bool           `json:"password_change"`
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !p.DryRun || p.Action != "update" || p.Address != "contact@example.org" || !p.PasswordChange || p.Before["quota_storage"] != float64(2000) || p.After["quota_storage"] != float64(10) {
		t.Fatalf("aperçu: %+v", p)
	}
}

func TestMailboxAPIErrorHidesPassword(t *testing.T) {
	f, asked := newFakeMail(t), 0
	f.failWith = `{"password":["` + testPassword + ` is too weak"]}`
	code, out, stderr := f.run(passwordEnv(&asked), "mailbox", "update", "contact@example.org", "--password", "--apply", "--json")
	if code != 1 || strings.Contains(out+stderr, testPassword) || !strings.Contains(stderr, "too weak") {
		t.Fatalf("code %d: %s", code, stderr)
	}
}

func TestMailboxPasswordErrorStopsWrite(t *testing.T) {
	f := newFakeMail(t)
	env := Env{ReadPassword: func() (string, error) { return readPasswordLine(strings.NewReader("")) }}
	code, _, _ := f.run(env, "mailbox", "create", "new@example.org", "--apply")
	if code != 2 || len(f.writes) != 0 {
		t.Fatalf("code %d, écritures %v", code, f.writes)
	}
}

// pflag recopie la valeur refusée dans son message : elle ne doit pas sortir.
func TestMailboxPasswordWithEqualsValueIsNotEchoed(t *testing.T) {
	f, asked := newFakeMail(t), 0
	for _, args := range [][]string{
		{"mailbox", "update", "contact@example.org", "--password=" + testPassword},
		{"mailbox", "create", "new@example.org", "--password=" + testPassword},
	} {
		code, out, stderr := f.run(passwordEnv(&asked), args...)
		if code != 2 || strings.Contains(out+stderr, testPassword) {
			t.Fatalf("code %d: %s", code, stderr)
		}
	}
}
