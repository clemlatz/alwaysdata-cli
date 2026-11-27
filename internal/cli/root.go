package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
)

// Env regroupe la configuration lue dans l'environnement.
type Env struct {
	APIKey  string
	Account string
	BaseURL string
	// ReadPassword lit le mot de passe d'une boîte mail.
	ReadPassword func() (string, error)
}

func EnvFromOS() Env {
	return Env{
		APIKey:  os.Getenv("ALWAYSDATA_API_KEY"),
		Account: os.Getenv("ALWAYSDATA_ACCOUNT"),
		BaseURL: api.DefaultBaseURL,

		ReadPassword: readPasswordFromOS,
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
	if a.env.APIKey == "" {
		return nil, &api.Error{Kind: api.KindAuth, Message: "ALWAYSDATA_API_KEY is not set: create an API token in your alwaysdata profile and export it"}
	}
	return api.New(a.env.BaseURL, a.env.APIKey, a.env.Account), nil
}

// Run exécute une commande avec les arguments donnés et renvoie le code de sortie.
func Run(args []string, env Env, stdout, stderr io.Writer) int {
	a := &app{env: env, out: stdout}
	root := &cobra.Command{
		Use:   "ad",
		Short: "Manage your alwaysdata account from the command line",
		Long: `Manage your alwaysdata account through its API.

Authentication: set ALWAYSDATA_API_KEY (API token from your alwaysdata profile)
and, if needed, ALWAYSDATA_ACCOUNT (account name).

Use --json for machine-readable output. Commands that change something only
show a preview unless --apply is given.`,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	root.PersistentFlags().BoolVar(&a.asJSON, "json", false, "output raw JSON (errors are JSON on stderr)")
	root.AddCommand(newRecordCmd(a), newMailboxCmd(a))

	if err := root.Execute(); err != nil {
		RenderError(stderr, err, a.asJSON)
		return asAPIError(err).ExitCode()
	}
	return 0
}
