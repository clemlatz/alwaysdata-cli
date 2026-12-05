// Package credentials conserve la clé API dans le trousseau du système.
package credentials

import (
	"encoding/json"
	"errors"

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
	if err := keyring.Delete(service, user); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
