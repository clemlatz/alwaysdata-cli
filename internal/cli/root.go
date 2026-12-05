package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
	"alwaysdata-cli/internal/credentials"
)

// Env regroupe tout ce qui vient de l'extérieur du programme.
type Env struct {
	APIKey  string
	Account string
	BaseURL string
	// Store conserve la clé enregistrée ; nil si rien ne peut l'être.
	Store credentials.Store
	// ReadPassword lit le mot de passe d'une boîte mail.
	ReadPassword func() (string, error)
	// ReadAPIKey et PromptAccount servent à `auth login`.
	ReadAPIKey    func() (string, error)
	PromptAccount func() (string, error)
}

func EnvFromOS() Env {
	return Env{
		APIKey:  os.Getenv("ALWAYSDATA_API_KEY"),
		Account: os.Getenv("ALWAYSDATA_ACCOUNT"),
		BaseURL: api.DefaultBaseURL,
		Store:   credentials.Keychain{},

		ReadPassword:  readPasswordFromOS,
		ReadAPIKey:    readAPIKeyFromOS,
		PromptAccount: promptAccountFromOS,
	}
}

// Execute lance le programme et renvoie le code de sortie.
func Execute() int {
	return Run(os.Args[1:], EnvFromOS(), os.Stdout, os.Stderr)
}

// app porte ce que les commandes partagent : configuration, sortie, option --json.
type app struct {
	env    Env
	out    io.Writer
	asJSON bool
}

func (a *app) client() (*api.Client, error) {
	creds, _, err := a.credentials()
	if err != nil {
		return nil, err
	}
	return api.New(a.env.BaseURL, creds.APIKey, creds.Account), nil
}

// Run exécute une commande avec les arguments donnés et renvoie le code de sortie.
func Run(args []string, env Env, stdout, stderr io.Writer) int {
	a := &app{env: env, out: stdout}
	root := &cobra.Command{
		Use:   "ad",
		Short: "Manage your alwaysdata account from the command line",
		Long: `Manage your alwaysdata account through its API.

Authentication: run "ad auth login" once to save your API token (from your
alwaysdata profile) in the system keychain, or set ALWAYSDATA_API_KEY and, if
needed, ALWAYSDATA_ACCOUNT (account name).

Use --json for machine-readable output. Commands that change something only
show a preview unless --apply is given.`,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	root.PersistentFlags().BoolVar(&a.asJSON, "json", false, "output raw JSON (errors are JSON on stderr)")
	root.AddCommand(newAuthCmd(a), newRecordCmd(a), newMailboxCmd(a))

	if err := root.Execute(); err != nil {
		RenderError(stderr, err, a.asJSON)
		return asAPIError(err).ExitCode()
	}
	return 0
}
