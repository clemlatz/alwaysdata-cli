package cli

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
)

const noCopyWarning = "no copy of incoming mail will be kept in this mailbox (use --keep-copy to keep one)"

const passwordHelp = `The password is never a command-line value. It is asked for only with --apply:
typed twice at a hidden prompt, or, when standard input is not a terminal, read
from its first line (e.g. pass show mail/contact | ad mailbox ... --apply).`

// megabytes convertit un quota saisi au format que renvoie l'API.
func megabytes(quota *int) *float64 {
	if quota == nil {
		return nil
	}
	v := float64(*quota)
	return &v
}

// MailboxPreview décrit ce qu'une écriture sur une boîte ferait.
type MailboxPreview struct {
	DryRun         bool         `json:"dry_run"`
	Action         string       `json:"action"`
	Address        string       `json:"address"`
	Before         *api.Mailbox `json:"before"`
	After          api.Mailbox  `json:"after"`
	PasswordChange bool         `json:"password_change"`
	Warnings       []string     `json:"warnings"`
}

func newMailboxPreview(action, address string, before *api.Mailbox, after api.Mailbox, passwordChange bool) MailboxPreview {
	warnings := []string{}
	if after.RedirectEnabled && !after.RedirectLocalCopy {
		warnings = append(warnings, noCopyWarning)
	}
	return MailboxPreview{DryRun: true, Action: action, Address: address, Before: before, After: after, PasswordChange: passwordChange, Warnings: warnings}
}

// RenderMailboxPreview écrit l'aperçu (avant / après), sans le mot de passe.
func RenderMailboxPreview(w io.Writer, p MailboxPreview, asJSON bool) error {
	if asJSON {
		return writeJSON(w, p)
	}
	fmt.Fprintf(w, "Preview (%s) — nothing has been changed.\n\n", p.Action)
	if p.Before != nil {
		fmt.Fprintln(w, "Before:")
		if err := RenderMailbox(w, *p.Before, p.Address, false); err != nil {
			return err
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "After:")
	if err := RenderMailbox(w, p.After, p.Address, false); err != nil {
		return err
	}
	if p.PasswordChange {
		fmt.Fprintln(w, "\nPassword: will be set; it is asked for when run with --apply.")
	} else {
		fmt.Fprintln(w, "\nPassword: unchanged.")
	}
	for _, warning := range p.Warnings {
		fmt.Fprintf(w, "Warning: %s.\n", warning)
	}
	fmt.Fprintln(w, "\nRe-run with --apply to make this change.")
	return nil
}

// parseDestinations accepte plusieurs --redirect-to, ou des adresses séparées
// par des virgules ou des espaces ; l'API les attend séparées par des espaces.
func parseDestinations(values []string) (string, error) {
	var all []string
	for _, value := range values {
		all = append(all, strings.FieldsFunc(value, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })...)
	}
	if len(all) == 0 {
		return "", api.UsageErrorf("--redirect-to needs at least one address (use --no-redirect to stop redirecting)")
	}
	for _, address := range all {
		if _, _, err := splitAddress(address); err != nil {
			return "", err
		}
	}
	return strings.Join(all, " "), nil
}

func validateQuota(quota int) error {
	if quota <= 0 {
		return api.UsageErrorf("--quota must be a strictly positive number of MB")
	}
	return nil
}

// askPassword lit le mot de passe par le moyen fourni par l'environnement.
func (a *app) askPassword() (string, error) {
	if a.env.ReadPassword == nil {
		return "", api.UsageErrorf("no way to read a password")
	}
	return a.env.ReadPassword()
}

// hidePasswordValue remplace l'erreur de flag qui recopierait un mot de passe
// passé par erreur sous la forme --password=...
func hidePasswordValue(cmd *cobra.Command, err error) error {
	if strings.Contains(err.Error(), `"--password"`) {
		return api.UsageErrorf("--password takes no value: the password is asked for with --apply")
	}
	return err
}

func newMailboxCreateCmd(a *app) *cobra.Command {
	var (
		quota           int
		note            string
		redirectTo      []string
		keepCopy, apply bool
	)
	cmd := &cobra.Command{
		Use:   "create <address>",
		Short: "Create a mailbox (preview unless --apply)",
		Long: `Create a mailbox on a domain of the account. A password is required.
Settings you do not pass keep the alwaysdata defaults.

Without --apply nothing is changed: the mailbox that would be created is shown.
With --redirect-to, no copy of incoming mail is kept in the mailbox unless you
also pass --keep-copy.

` + passwordHelp,
		Example: `  ad mailbox create contact@example.org --quota 2000 --note "Front desk"
  ad mailbox create contact@example.org --redirect-to me@other.net --keep-copy --apply`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, domainName, err := splitAddress(args[0])
			if err != nil {
				return err
			}
			flags := cmd.Flags()
			in := api.MailboxInput{Name: name, Annotation: note}
			if flags.Changed("quota") {
				if err := validateQuota(quota); err != nil {
					return err
				}
				in.QuotaEnabled, in.QuotaStorage = true, &quota
			}
			if flags.Changed("redirect-to") {
				to, err := parseDestinations(redirectTo)
				if err != nil {
					return err
				}
				in.RedirectEnabled, in.RedirectTo, in.RedirectLocalCopy = true, &to, keepCopy
			} else if flags.Changed("keep-copy") {
				return api.UsageErrorf("--keep-copy only applies to a redirection: add --redirect-to")
			}

			client, err := a.client()
			if err != nil {
				return err
			}
			domain, err := client.ResolveDomain(domainName)
			if err != nil {
				return err
			}
			boxes, err := client.ListMailboxes()
			if err != nil {
				return err
			}
			address := name + "@" + domain.Name
			if _, exists := findMailbox(boxes, domain.ID, name); exists {
				return api.UsageErrorf("mailbox %s already exists: use `ad mailbox update`", address)
			}
			in.Domain = domain.ID
			if !apply {
				after := api.Mailbox{
					Domain: api.DomainRef(domain.ID), Name: name, QuotaEnabled: in.QuotaEnabled, QuotaStorage: megabytes(in.QuotaStorage),
					RedirectEnabled: in.RedirectEnabled, RedirectTo: in.RedirectTo, RedirectLocalCopy: in.RedirectLocalCopy, Annotation: note,
				}
				return RenderMailboxPreview(a.out, newMailboxPreview("create", address, nil, after, true), a.asJSON)
			}
			if in.Password, err = a.askPassword(); err != nil {
				return err
			}
			box, err := client.CreateMailbox(in)
			if err != nil {
				return err
			}
			return RenderMailbox(a.out, box, address, a.asJSON)
		},
	}
	f := cmd.Flags()
	f.IntVar(&quota, "quota", 0, "storage limit in MB (no limit if not set)")
	f.StringVar(&note, "note", "", "free-form note")
	f.StringArrayVar(&redirectTo, "redirect-to", nil, "forward mail to these addresses (repeatable or comma-separated)")
	f.BoolVar(&keepCopy, "keep-copy", false, "keep a copy of forwarded mail in the mailbox")
	f.BoolVar(&apply, "apply", false, applyHelp)
	return cmd
}

// mailboxChanges porte les options de `mailbox update`.
type mailboxChanges struct {
	quota                int
	noQuota              bool
	note                 string
	redirectTo           []string
	noRedirect           bool
	keepCopy, noKeepCopy bool
	password             bool
}

// build traduit les options en modification de la boîte current, et donne
// l'état qui en résulterait. changed dit si une option a été passée.
func (c mailboxChanges) build(current api.Mailbox, changed func(string) bool) (api.MailboxPatch, api.Mailbox, error) {
	var patch api.MailboxPatch
	after := current
	yes, no := true, false
	fail := func(err error) (api.MailboxPatch, api.Mailbox, error) { return api.MailboxPatch{}, api.Mailbox{}, err }

	if changed("quota") {
		if err := validateQuota(c.quota); err != nil {
			return fail(err)
		}
		patch.QuotaEnabled, patch.QuotaStorage = &yes, &c.quota
		after.QuotaEnabled, after.QuotaStorage = true, megabytes(&c.quota)
	}
	if c.noQuota {
		patch.QuotaEnabled = &no
		after.QuotaEnabled = false
	}
	if changed("note") {
		patch.Annotation = &c.note
		after.Annotation = c.note
	}
	if changed("redirect-to") {
		to, err := parseDestinations(c.redirectTo)
		if err != nil {
			return fail(err)
		}
		patch.RedirectEnabled, patch.RedirectTo = &yes, &to
		after.RedirectEnabled, after.RedirectTo = true, &to
		if !current.RedirectEnabled {
			// Nouvelle redirection : ne pas reprendre un ancien réglage de copie.
			patch.RedirectLocalCopy = &no
			after.RedirectLocalCopy = false
		}
	}
	if c.noRedirect {
		patch.RedirectEnabled = &no
		after.RedirectEnabled = false
	}
	if changed("keep-copy") || c.noKeepCopy {
		if !after.RedirectEnabled {
			return fail(api.UsageErrorf("--keep-copy and --no-keep-copy need an active redirection"))
		}
		keep := !c.noKeepCopy && c.keepCopy
		patch.RedirectLocalCopy = &keep
		after.RedirectLocalCopy = keep
	}
	if patch == (api.MailboxPatch{}) && !c.password {
		return fail(api.UsageErrorf("nothing to change: pass --password, --quota, --no-quota, --note, --redirect-to, --no-redirect, --keep-copy or --no-keep-copy"))
	}
	return patch, after, nil
}

func newMailboxUpdateCmd(a *app) *cobra.Command {
	var (
		changes mailboxChanges
		apply   bool
	)
	cmd := &cobra.Command{
		Use:   "update <address>",
		Short: "Update a mailbox (preview unless --apply)",
		Long: `Update the password, quota, note or redirection of a mailbox, given by its
e-mail address. Only what you pass is changed. The address cannot be changed.

Without --apply nothing is changed: a before/after preview is shown.
--redirect-to replaces the whole list of destinations. When it turns a
redirection on, no copy of incoming mail is kept unless you pass --keep-copy;
on an active redirection the copy setting stays as it is.

` + passwordHelp,
		Example: `  ad mailbox update contact@example.org --redirect-to me@other.net --keep-copy
  ad mailbox update contact@example.org --no-redirect --apply
  ad mailbox update contact@example.org --password --apply`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.client()
			if err != nil {
				return err
			}
			found, domain, err := resolveMailbox(client, args[0])
			if err != nil {
				return err
			}
			current, err := client.GetMailbox(found.ID)
			if err != nil {
				return err
			}
			patch, after, err := changes.build(current, cmd.Flags().Changed)
			if err != nil {
				return err
			}
			address := current.Name + "@" + domain.Name
			if !apply {
				return RenderMailboxPreview(a.out, newMailboxPreview("update", address, &current, after, changes.password), a.asJSON)
			}
			if changes.password {
				password, err := a.askPassword()
				if err != nil {
					return err
				}
				patch.Password = &password
			}
			box, err := client.UpdateMailbox(current.ID, patch)
			if err != nil {
				return err
			}
			return RenderMailbox(a.out, box, address, a.asJSON)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&changes.password, "password", false, "set a new password (asked for with --apply; takes no value)")
	f.IntVar(&changes.quota, "quota", 0, "new storage limit in MB")
	f.BoolVar(&changes.noQuota, "no-quota", false, "remove the storage limit")
	f.StringVar(&changes.note, "note", "", "new note (empty to clear it)")
	f.StringArrayVar(&changes.redirectTo, "redirect-to", nil, "forward mail to these addresses, replacing the current list")
	f.BoolVar(&changes.noRedirect, "no-redirect", false, "stop forwarding mail")
	f.BoolVar(&changes.keepCopy, "keep-copy", false, "keep a copy of forwarded mail in the mailbox")
	f.BoolVar(&changes.noKeepCopy, "no-keep-copy", false, "stop keeping a copy of forwarded mail")
	f.BoolVar(&apply, "apply", false, applyHelp)
	cmd.MarkFlagsMutuallyExclusive("quota", "no-quota")
	cmd.MarkFlagsMutuallyExclusive("redirect-to", "no-redirect")
	cmd.MarkFlagsMutuallyExclusive("keep-copy", "no-keep-copy")
	cmd.SetFlagErrorFunc(hidePasswordValue)
	return cmd
}
