// Package credentials conserve la clé API dans le trousseau du système.
package credentials

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"
)

// Entrée unique du trousseau : un seul compte est géré.
const (
	service = "alwaysdata-cli"
	user    = "default"
)

// Credentials est ce qu'il faut pour appeler l'API.
type Credentials struct {
	APIKey  string `json:"api_key"`
	Account string `json:"account,omitempty"`
}

// ErrNotFound signale qu'aucune clé n'est enregistrée.
var ErrNotFound = errors.New("no saved credentials")

// ErrNoKeychain signale qu'aucun trousseau n'est joignable.
var ErrNoKeychain = errors.New("no system keychain")

// noKeychain ne reconnaît que les erreurs qui signifient l'absence de
// trousseau, pas son échec (verrouillé, refusé...).
func noKeychain(err error) bool {
	var dbusErr dbus.Error
	var execErr *exec.Error
	switch {
	case errors.Is(err, keyring.ErrUnsupportedPlatform):
		return true
	case errors.As(err, &dbusErr):
		// Pas de Secret Service sur le bus.
		return dbusErr.Name == "org.freedesktop.DBus.Error.ServiceUnknown"
	case errors.As(err, &execErr):
		// Pas de bus de session, et rien pour en lancer un.
		return execErr.Name == "dbus-launch" && errors.Is(execErr.Err, exec.ErrNotFound)
	}
	return false
}

// Store conserve les identifiants.
type Store interface {
	Load() (Credentials, error)
	Save(Credentials) error
	// Delete réussit aussi quand rien n'est enregistré.
	Delete() error
}

// Keychain est le Store fondé sur le trousseau du système.
type Keychain struct{}

func (Keychain) Load() (Credentials, error) {
	raw, err := keyring.Get(service, user)
	if errors.Is(err, keyring.ErrNotFound) {
		return Credentials{}, ErrNotFound
	}
	if err != nil {
		return Credentials{}, err
	}
	var c Credentials
	// L'erreur de décodage est écartée : elle pourrait citer le secret.
	if json.Unmarshal([]byte(raw), &c) != nil || c.APIKey == "" {
		return Credentials{}, errors.New("the saved entry is unreadable")
	}
	return c, nil
}

func (Keychain) Save(c Credentials) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return keyring.Set(service, user, string(raw))
}

func (Keychain) Delete() error {
	err := keyring.Delete(service, user)
	switch {
	case err == nil || errors.Is(err, keyring.ErrNotFound):
		return nil
	case noKeychain(err):
		return fmt.Errorf("%w: %w", ErrNoKeychain, err)
	}
	return err
}
