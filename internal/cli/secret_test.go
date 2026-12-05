package cli

import (
	"strings"
	"testing"

	"alwaysdata-cli/internal/api"
)

func TestReadAPIKeyLine(t *testing.T) {
	for input, want := range map[string]string{"  abc \r\nrest\n": "abc", "abc": "abc"} {
		if got, err := readAPIKeyLine(strings.NewReader(input)); err != nil || got != want {
			t.Errorf("%q: got %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "   \n", "ab cd\n"} {
		_, err := readAPIKeyLine(strings.NewReader(input))
		if err == nil || asAPIError(err).Kind != api.KindUsage {
			t.Errorf("%q: err = %v", input, err)
			continue
		}
		if strings.Contains(err.Error(), "ab cd") {
			t.Errorf("valeur recopiée: %v", err)
		}
	}
}
