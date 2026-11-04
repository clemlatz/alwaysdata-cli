package cli

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
)

func newRecordCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "record",
		Short: "Manage DNS records",
	}
	cmd.AddCommand(newRecordListCmd(a), newRecordShowCmd(a), newRecordCreateCmd(a), newRecordUpdateCmd(a))
	return cmd
}

func newRecordListCmd(a *app) *cobra.Command {
	var recordType string
	cmd := &cobra.Command{
		Use:   "list <domain>",
		Short: "List the DNS records of a domain",
		Long: `List the DNS records of a domain, given by its name (e.g. example.org).
The table shows "@" for the domain itself (empty name).`,
		Example: `  alwaysdata record list example.org
  alwaysdata record list example.org --type TXT
  alwaysdata record list example.org --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.client()
			if err != nil {
				return err
			}
			domain, err := client.ResolveDomain(args[0])
			if err != nil {
				return err
			}
			recs, err := client.ListRecords(domain.ID)
			if err != nil {
				return err
			}
			if recordType != "" {
				var filtered []api.Record
				for _, r := range recs {
					if strings.EqualFold(r.Type, recordType) {
						filtered = append(filtered, r)
					}
				}
				recs = filtered
			}
			return RenderRecords(a.out, recs, a.asJSON)
		},
	}
	cmd.Flags().StringVar(&recordType, "type", "", "only show records of this type (A, AAAA, MX, TXT, ...)")
	return cmd
}

func newRecordShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "show <id>",
		Short:   "Show one DNS record",
		Long:    "Show one DNS record by its numeric id (see `alwaysdata record list`).",
		Example: "  alwaysdata record show 123456",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return api.UsageErrorf("record id must be a number, got %q", args[0])
			}
			client, err := a.client()
			if err != nil {
				return err
			}
			rec, err := client.GetRecord(id)
			if err != nil {
				return err
			}
			return RenderRecord(a.out, rec, a.asJSON)
		},
	}
}
