package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"golang.org/x/term"

	"alwaysdata-cli/internal/api"
)

// cleanAPIKey retire les blancs autour d'une clé collée. La valeur n'est jamais
// citée dans les erreurs.
func cleanAPIKey(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", api.UsageErrorf("empty API key: type it when asked, or send it on standard input")
	}
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return "", api.UsageErrorf("the API key must not contain spaces")
	}
	return s, nil
}

// readAPIKeyLine lit la clé sur la première ligne de r.
func readAPIKeyLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", api.UsageErrorf("cannot read the API key: %v", err)
	}
	return cleanAPIKey(line)
}

// readAPIKeyFromOS utilise une saisie masquée sur un terminal, et lit sinon
// l'entrée standard.
func readAPIKeyFromOS() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return readAPIKeyLine(os.Stdin)
	}
	stop, err := restoreOnInterrupt(fd)
	if err != nil {
		return "", api.UsageErrorf("cannot read the API key: %v", err)
	}
	defer stop()

	fmt.Fprint(os.Stderr, "API key: ")
	raw, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", api.UsageErrorf("cannot read the API key: %v", err)
	}
	return cleanAPIKey(string(raw))
}

// promptAccountFromOS demande le nom du compte, seulement sur un terminal.
func promptAccountFromOS() (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", nil
	}
	fmt.Fprint(os.Stderr, "Account name (optional): ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", api.UsageErrorf("cannot read the account name: %v", err)
	}
	return strings.TrimSpace(line), nil
}
