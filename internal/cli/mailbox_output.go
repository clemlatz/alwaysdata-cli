package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"alwaysdata-cli/internal/api"
)

func displayQuota(b api.Mailbox) string {
	if !b.QuotaEnabled || b.QuotaStorage == nil {
		return "none"
	}
	return strconv.FormatFloat(*b.QuotaStorage, 'f', -1, 64) + " MB"
}

// displayRedirect donne les destinataires d'une redirection active.
func displayRedirect(b api.Mailbox) string {
	if !b.RedirectEnabled || b.RedirectTo == nil {
		return "-"
	}
	return strings.Join(strings.Fields(*b.RedirectTo), " ")
}

func displayLocalCopy(b api.Mailbox) string {
	switch {
	case !b.RedirectEnabled:
		return "-"
	case b.RedirectLocalCopy:
		return "yes"
	default:
		return "no"
	}
}

// RenderMailboxes écrit une liste de boîtes. domains associe id et nom de domaine.
func RenderMailboxes(w io.Writer, boxes []api.Mailbox, domains map[int]string, asJSON bool) error {
	if asJSON {
		return writeJSON(w, boxes)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ADDRESS\tQUOTA\tREDIRECT TO\tLOCAL COPY\tNOTE")
	for _, b := range boxes {
		fmt.Fprintf(tw, "%s@%s\t%s\t%s\t%s\t%s\n", b.Name, domains[b.Domain.ID()], displayQuota(b), displayRedirect(b), displayLocalCopy(b), b.Annotation)
	}
	return tw.Flush()
}

// RenderMailbox écrit une seule boîte : champs lisibles, ou JSON.
func RenderMailbox(w io.Writer, b api.Mailbox, address string, asJSON bool) error {
	if asJSON {
		return writeJSON(w, b)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if b.ID != 0 {
		fmt.Fprintf(tw, "ID\t%d\n", b.ID)
	}
	fmt.Fprintf(tw, "Address\t%s\n", address)
	fmt.Fprintf(tw, "Quota\t%s\n", displayQuota(b))
	fmt.Fprintf(tw, "Redirect to\t%s\n", displayRedirect(b))
	fmt.Fprintf(tw, "Keeps local copy\t%s\n", displayLocalCopy(b))
	fmt.Fprintf(tw, "Note\t%s\n", b.Annotation)
	return tw.Flush()
}
