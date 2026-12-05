package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
	"alwaysdata-cli/internal/credentials"
)

// authStatus est le résultat de `auth status`. Valid est nil quand la clé n'a
// pas pu être vérifiée.
type authStatus struct {
	Source  string `json:"source"`
	Account string `json:"account"`
	Valid   *bool  `json:"valid"`
}

// checkKey vérifie une clé par une lecture peu coûteuse.
func (a *app) checkKey(key, account string) error {
	_, err := api.New(a.env.BaseURL, key, account).ListDomains()
	return err
}

func keychainError(format string, args ...any) error {
	return &api.Error{Kind: api.KindAuth, Message: fmt.Sprintf(format, args...) + " — set ALWAYSDATA_API_KEY instead"}
}

// Les arguments et options refusés ne sont jamais recopiés : ils peuvent
// contenir la clé.
func noSecretArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return api.UsageErrorf("`%s` takes no argument: the API key is never passed on the command line", cmd.CommandPath())
	}
	return nil
}

func hideFlagError(cmd *cobra.Command, _ error) error {
	return api.UsageErrorf("invalid option: see `%s --help` (the API key is never passed on the command line)", cmd.CommandPath())
}

func newAuthCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Save or check the API key",
		Long: `Save the API key in the system keychain, so it does not have to be provided
on every use. ALWAYSDATA_API_KEY, when set, takes precedence over the saved key
(with --json, login and logout report it as "environment_overrides").
These commands only change local state: they need no --apply.`,
		// Sans RunE, cobra accepterait un nom inconnu et sortirait avec 0.
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return api.UsageErrorf("unknown subcommand: see `%s --help`", cmd.CommandPath())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	// Hérité par les sous-commandes.
	cmd.SetFlagErrorFunc(hideFlagError)
	cmd.AddCommand(newAuthLoginCmd(a), newAuthStatusCmd(a), newAuthLogoutCmd(a))
	return cmd
}

func newAuthLoginCmd(a *app) *cobra.Command {
	var account string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Check an API key and save it",
		Long: `Ask for an API key (API token from your alwaysdata profile), check it against
the API, then save it in the system keychain, replacing any saved key.

The key is never a command-line value: it is typed at a hidden prompt, or, when
standard input is not a terminal, read from its first line. The account name is
then only taken from --account.`,
		Example: `  ad auth login
  pass show alwaysdata/api-key | ad auth login --account myaccount`,
		Args: noSecretArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.env.Store == nil {
				return keychainError("no system keychain available")
			}
			if a.env.ReadAPIKey == nil {
				return api.UsageErrorf("no way to read an API key")
			}
			key, err := a.env.ReadAPIKey()
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("account") && a.env.PromptAccount != nil {
				if account, err = a.env.PromptAccount(); err != nil {
					return err
				}
			}
			if err := a.checkKey(key, account); err != nil {
				return err
			}
			if err := a.env.Store.Save(credentials.Credentials{APIKey: key, Account: account}); err != nil {
				return keychainError("cannot save the API key in the system keychain: %v", err)
			}
			if a.asJSON {
				return writeJSON(a.out, map[string]any{"saved": true, "account": account, "environment_overrides": a.env.APIKey != ""})
			}
			fmt.Fprintln(a.out, "Key saved to the system keychain.")
			if a.env.APIKey != "" {
				fmt.Fprintln(a.out, "Note: ALWAYSDATA_API_KEY is set and takes precedence over the saved key.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&account, "account", "", "account name (asked for on a terminal if not passed)")
	return cmd
}

func newAuthStatusCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show which API key is used and whether it works",
		Long: `Show where the credentials come from (environment, keychain or none), the
account name, and whether the API accepts the key. The key is never shown.`,
		Args: noSecretArgs,
		RunE: func(*cobra.Command, []string) error {
			creds, source, err := a.credentials()
			status := authStatus{Source: source, Account: creds.Account}
			key := "-"
			if err == nil {
				err = a.checkKey(creds.APIKey, creds.Account)
				valid := err == nil
				switch {
				case valid:
					key, status.Valid = "accepted", &valid
				case asAPIError(err).Kind == api.KindAuth:
					key, status.Valid = "refused", &valid
				default:
					key = "not checked"
				}
			}
			if a.asJSON {
				if writeErr := writeJSON(a.out, status); writeErr != nil {
					return writeErr
				}
				return err
			}
			account := status.Account
			if account == "" {
				account = "-"
			}
			tw := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
			fmt.Fprintf(tw, "Source\t%s\nAccount\t%s\nKey\t%s\n", status.Source, account, key)
			if writeErr := tw.Flush(); writeErr != nil {
				return writeErr
			}
			return err
		},
	}
}

func newAuthLogoutCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the saved API key",
		Args:  noSecretArgs,
		RunE: func(*cobra.Command, []string) error {
			// Sans trousseau joignable, il n'y a rien à faire : ce n'est pas un échec.
			removed := a.env.Store != nil
			if removed {
				err := a.env.Store.Delete()
				switch {
				case errors.Is(err, credentials.ErrNoKeychain):
					removed = false
				case err != nil:
					return keychainError("cannot remove the saved API key from the system keychain: %v", err)
				}
			}
			if a.asJSON {
				return writeJSON(a.out, map[string]any{"removed": removed, "environment_overrides": a.env.APIKey != ""})
			}
			if removed {
				fmt.Fprintln(a.out, "Saved key removed.")
			} else {
				fmt.Fprintln(a.out, "No system keychain is reachable from this session: nothing was removed.")
			}
			if a.env.APIKey != "" {
				fmt.Fprintln(a.out, "Note: ALWAYSDATA_API_KEY is still set and will be used.")
			}
			return nil
		},
	}
}
