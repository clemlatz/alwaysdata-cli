package credentials

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"
)

func TestKeychainRoundTrip(t *testing.T) {
	keyring.MockInit()
	var k Keychain
	for _, want := range []Credentials{{APIKey: "KEY1", Account: "acme"}, {APIKey: "KEY2"}} {
		if err := k.Save(want); err != nil {
			t.Fatal(err)
		}
		got, err := k.Load()
		if err != nil || got != want {
			t.Fatalf("got %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestKeychainLoadEmpty(t *testing.T) {
	keyring.MockInit()
	if _, err := (Keychain{}).Load(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestKeychainDelete(t *testing.T) {
	keyring.MockInit()
	var k Keychain
	if err := k.Save(Credentials{APIKey: "KEY1"}); err != nil {
		t.Fatal(err)
	}
	if err := k.Delete(); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Load(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if err := k.Delete(); err != nil {
		t.Fatalf("second delete: %v", err)
	}
}

func TestKeychainCorruptEntry(t *testing.T) {
	keyring.MockInit()
	if err := keyring.Set(service, user, "nope"); err != nil {
		t.Fatal(err)
	}
	var k Keychain
	_, err := k.Load()
	if err == nil || errors.Is(err, ErrNotFound) || strings.Contains(err.Error(), "nope") {
		t.Fatalf("err = %v", err)
	}
	if err := k.Delete(); err != nil {
		t.Fatal(err)
	}
}

func TestKeychainUnavailable(t *testing.T) {
	backend := errors.New("no secret service")
	keyring.MockInitWithError(backend)
	var k Keychain
	_, loadErr := k.Load()
	for name, err := range map[string]error{"load": loadErr, "save": k.Save(Credentials{APIKey: "K"}), "delete": k.Delete()} {
		if !errors.Is(err, backend) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestKeychainDeleteWithoutKeychain(t *testing.T) {
	cases := []struct {
		backend error
		absent  bool
	}{
		{keyring.ErrUnsupportedPlatform, true},
		{dbus.Error{Name: "org.freedesktop.DBus.Error.ServiceUnknown"}, true},
		{&exec.Error{Name: "dbus-launch", Err: exec.ErrNotFound}, true},
		// Trousseau présent mais en échec : une clé peut y rester.
		{dbus.Error{Name: "org.freedesktop.Secret.Error.IsLocked"}, false},
		{&exec.Error{Name: "security", Err: exec.ErrNotFound}, false},
		{errors.New("boom"), false},
	}
	for _, c := range cases {
		keyring.MockInitWithError(c.backend)
		err := (Keychain{}).Delete()
		if err == nil || errors.Is(err, ErrNoKeychain) != c.absent {
			t.Errorf("%v: err = %v", c.backend, err)
		}
	}
}
