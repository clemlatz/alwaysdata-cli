package cli

import (
	"strings"
	"testing"
)

func TestReadPasswordLineTakesFirstLineWithoutCR(t *testing.T) {
	for input, want := range map[string]string{
		"pw": "pw", "pw\n": "pw", "pw\r\n": "pw", "pw\r\nlogin: bob\r\n": "pw", " with spaces \n": " with spaces ",
	} {
		got, err := readPasswordLine(strings.NewReader(input))
		if err != nil || got != want {
			t.Errorf("%q: %q, %v", input, got, err)
		}
	}
}

func TestReadPasswordLineRefusesEmpty(t *testing.T) {
	for _, input := range []string{"", "\n", "\r\n", "\nsecond\n"} {
		if got, err := readPasswordLine(strings.NewReader(input)); err == nil {
			t.Errorf("%q accepté : %q", input, got)
		}
	}
}

func TestConfirmPassword(t *testing.T) {
	answers := func(values ...string) func(string) (string, error) {
		return func(string) (string, error) {
			v := values[0]
			values = values[1:]
			return v, nil
		}
	}
	if got, err := confirmPassword(answers("pw", "pw")); err != nil || got != "pw" {
		t.Fatalf("%q, %v", got, err)
	}
	if _, err := confirmPassword(answers("pw", "autre")); err == nil {
		t.Fatal("saisies différentes acceptées")
	}
	if _, err := confirmPassword(answers("")); err == nil {
		t.Fatal("mot de passe vide accepté")
	}
}
