package cli

import (
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
)

func newMailboxCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mailbox",
		Short: "Manage mailboxes",
		Long: `Manage mailboxes, each designated by its e-mail address.
Mailboxes can be listed and shown, but not deleted or renamed.`,
	}
	cmd.AddCommand(newMailboxListCmd(a), newMailboxShowCmd(a), newMailboxCreateCmd(a), newMailboxUpdateCmd(a))
	return cmd
}

// splitAddress sépare une adresse e-mail en nom et domaine.
func splitAddress(s string) (name, domain string, err error) {
	name, domain, found := strings.Cut(s, "@")
	forbidden := func(r rune) bool { return unicode.IsSpace(r) || r == ',' }
	if !found || name == "" || domain == "" || strings.Contains(domain, "@") || strings.IndexFunc(s, forbidden) >= 0 {
		return "", "", api.UsageErrorf("invalid e-mail address %q (expected name@domain)", s)
	}
	return name, domain, nil
}

// findMailbox cherche la boîte name du domaine domainID parmi boxes.
func findMailbox(boxes []api.Mailbox, domainID int, name string) (api.Mailbox, bool) {
	for _, b := range boxes {
		if b.Domain.ID() == domainID && strings.EqualFold(b.Name, name) {
			return b, true
		}
	}
	return api.Mailbox{}, false
}

// resolveMailbox retrouve une boîte par son adresse.
func resolveMailbox(c *api.Client, address string) (api.Mailbox, api.Domain, error) {
	name, domainName, err := splitAddress(address)
	if err != nil {
		return api.Mailbox{}, api.Domain{}, err
	}
	domain, err := c.ResolveDomain(domainName)
	if err != nil {
		return api.Mailbox{}, api.Domain{}, err
	}
	boxes, err := c.ListMailboxes()
	if err != nil {
		return api.Mailbox{}, api.Domain{}, err
	}
	box, found := findMailbox(boxes, domain.ID, name)
	if !found {
		return api.Mailbox{}, api.Domain{}, &api.Error{Kind: api.KindNotFound, Message: "mailbox " + address + " not found (see `ad mailbox list " + domain.Name + "`)"}
	}
	return box, domain, nil
}

func newMailboxListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list [domain]",
		Short: "List mailboxes",
		Long:  "List the mailboxes of the account, or only those of one domain.",
		Example: `  ad mailbox list
  ad mailbox list example.org --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.client()
			if err != nil {
				return err
			}
			domains, err := client.ListDomains()
			if err != nil {
				return err
			}
			var only int
			if len(args) == 1 {
				domain, err := client.ResolveDomain(args[0])
				if err != nil {
					return err
				}
				only = domain.ID
			}
			boxes, err := client.ListMailboxes()
			if err != nil {
				return err
			}
			names := map[int]string{}
			for _, d := range domains {
				names[d.ID] = d.Name
			}
			shown := []api.Mailbox{}
			for _, b := range boxes {
				if only == 0 || b.Domain.ID() == only {
					shown = append(shown, b)
				}
			}
			return RenderMailboxes(a.out, shown, names, a.asJSON)
		},
	}
}

func newMailboxShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "show <address>",
		Short:   "Show one mailbox",
		Long:    "Show one mailbox, given by its e-mail address. The password is never shown.",
		Example: "  ad mailbox show contact@example.org",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.client()
			if err != nil {
				return err
			}
			found, domain, err := resolveMailbox(client, args[0])
			if err != nil {
				return err
			}
			box, err := client.GetMailbox(found.ID)
			if err != nil {
				return err
			}
			return RenderMailbox(a.out, box, box.Name+"@"+domain.Name, a.asJSON)
		},
	}
}
