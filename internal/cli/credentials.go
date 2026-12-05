package cli

import (
	"errors"
	"fmt"

	"alwaysdata-cli/internal/api"
	"alwaysdata-cli/internal/credentials"
)

// Provenance des identifiants.
const (
	sourceEnvironment = "environment"
	sourceKeychain    = "keychain"
	sourceNone        = "none"
)

// credentials choisit les identifiants : ceux de l'environnement, sinon ceux du
// trousseau. Le compte enregistré n'est jamais associé à une autre clé.
func (a *app) credentials() (credentials.Credentials, string, error) {
	if a.env.APIKey != "" {
		return credentials.Credentials{APIKey: a.env.APIKey, Account: a.env.Account}, sourceEnvironment, nil
	}
	fail := func(message string) (credentials.Credentials, string, error) {
		return credentials.Credentials{}, sourceNone, &api.Error{Kind: api.KindAuth, Message: message}
	}
	const missing = "no API key: run `ad auth login`, or set ALWAYSDATA_API_KEY"
	if a.env.Store == nil {
		return fail(missing)
	}
	saved, err := a.env.Store.Load()
	if errors.Is(err, credentials.ErrNotFound) {
		return fail(missing)
	}
	if err != nil {
		// La provenance reste le trousseau : c'est lui qui ne peut pas être lu.
		_, _, failure := fail(fmt.Sprintf("cannot read the saved API key from the system keychain: %v — set ALWAYSDATA_API_KEY, or run `ad auth login` again", err))
		return credentials.Credentials{}, sourceKeychain, failure
	}
	if a.env.Account != "" {
		saved.Account = a.env.Account
	}
	return saved, sourceKeychain, nil
}
