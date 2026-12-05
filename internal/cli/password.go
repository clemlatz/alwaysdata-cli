package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"

	"alwaysdata-cli/internal/api"
)

// readPasswordLine lit la première ligne de r, comme la produit `pass show`.
func readPasswordLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", api.UsageErrorf("cannot read the password: %v", err)
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	if line == "" {
		return "", api.UsageErrorf("empty password: type it when asked, or send it on standard input")
	}
	return line, nil
}

// confirmPassword demande le mot de passe deux fois avec read.
func confirmPassword(read func(prompt string) (string, error)) (string, error) {
	first, err := read("Mailbox password: ")
	if err != nil {
		return "", api.UsageErrorf("cannot read the password: %v", err)
	}
	if first == "" {
		return "", api.UsageErrorf("empty password")
	}
	second, err := read("Repeat password: ")
	if err != nil {
		return "", api.UsageErrorf("cannot read the password: %v", err)
	}
	if second != first {
		return "", api.UsageErrorf("the two passwords do not match; nothing has been changed")
	}
	return first, nil
}

// restoreOnInterrupt évite qu'une interruption pendant une saisie masquée
// laisse le terminal muet. stop met fin à la surveillance.
func restoreOnInterrupt(fd int) (stop func(), err error) {
	state, err := term.GetState(fd)
	if err != nil {
		return nil, err
	}
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		select {
		case <-signals:
			term.Restore(fd, state)
			fmt.Fprintln(os.Stderr)
			os.Exit(130)
		case <-done:
		}
	}()
	return func() {
		signal.Stop(signals)
		close(done)
	}, nil
}

// readPasswordFromOS utilise une saisie masquée sur un terminal, et lit sinon
// l'entrée standard.
func readPasswordFromOS() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return readPasswordLine(os.Stdin)
	}

	stop, err := restoreOnInterrupt(fd)
	if err != nil {
		return "", api.UsageErrorf("cannot read the password: %v", err)
	}
	defer stop()

	return confirmPassword(func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		raw, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		return string(raw), err
	})
}
