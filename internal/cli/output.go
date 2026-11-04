package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"alwaysdata-cli/internal/api"
)

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func displayName(name string) string {
	if name == "" {
		return "@" // le domaine lui-même
	}
	return name
}

func displayPriority(p *int) string {
	if p == nil {
		return "-"
	}
	return strconv.Itoa(*p)
}

// RenderRecords écrit une liste d'enregistrements : tableau, ou JSON brut.
func RenderRecords(w io.Writer, recs []api.Record, asJSON bool) error {
	if asJSON {
		if recs == nil {
			recs = []api.Record{}
		}
		return writeJSON(w, recs)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTYPE\tNAME\tVALUE\tTTL\tPRIORITY\tANNOTATION")
	for _, r := range recs {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%d\t%s\t%s\n", r.ID, r.Type, displayName(r.Name), r.Value, r.TTL, displayPriority(r.Priority), r.Annotation)
	}
	return tw.Flush()
}

// RenderRecord écrit un seul enregistrement : champs lisibles, ou JSON brut.
func RenderRecord(w io.Writer, rec api.Record, asJSON bool) error {
	if asJSON {
		return writeJSON(w, rec)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "ID\t%d\n", rec.ID)
	fmt.Fprintf(tw, "Type\t%s\n", rec.Type)
	fmt.Fprintf(tw, "Name\t%s\n", displayName(rec.Name))
	fmt.Fprintf(tw, "Value\t%s\n", rec.Value)
	fmt.Fprintf(tw, "TTL\t%d\n", rec.TTL)
	fmt.Fprintf(tw, "Priority\t%s\n", displayPriority(rec.Priority))
	fmt.Fprintf(tw, "Annotation\t%s\n", rec.Annotation)
	fmt.Fprintf(tw, "User defined\t%t\n", rec.IsUserDefined)
	fmt.Fprintf(tw, "Active\t%t\n", rec.IsActive)
	return tw.Flush()
}

// RenderPreview écrit l'aperçu d'une écriture (avant / après).
func RenderPreview(w io.Writer, p Preview, asJSON bool) error {
	if asJSON {
		return writeJSON(w, p)
	}
	fmt.Fprintf(w, "Preview (%s) — nothing has been changed.\n\n", p.Action)
	if p.Before != nil {
		fmt.Fprintln(w, "Before:")
		if err := RenderRecord(w, *p.Before, false); err != nil {
			return err
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "After:")
	if err := RenderRecord(w, p.After, false); err != nil {
		return err
	}
	fmt.Fprintln(w, "\nRe-run with --apply to make this change.")
	return nil
}

// RenderError écrit une erreur : texte, ou JSON {"error":{"kind","message"}}.
func RenderError(w io.Writer, err error, asJSON bool) {
	apiErr := asAPIError(err)
	if asJSON {
		writeJSON(w, map[string]any{"error": map[string]string{"kind": apiErr.Kind.Name(), "message": apiErr.Message}})
		return
	}
	fmt.Fprintf(w, "Error: %s\n", apiErr.Message)
}

// asAPIError convertit toute erreur en *api.Error. Les erreurs qui ne viennent
// pas du client (arguments invalides détectés par cobra) sont des erreurs d'usage.
func asAPIError(err error) *api.Error {
	if apiErr, ok := err.(*api.Error); ok {
		return apiErr
	}
	return &api.Error{Kind: api.KindUsage, Message: err.Error()}
}
