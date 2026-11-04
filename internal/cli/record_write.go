package cli

import (
	"strconv"

	"github.com/spf13/cobra"

	"alwaysdata-cli/internal/api"
)

const applyHelp = "actually make the change (without it, only a preview is shown)"

func newRecordCreateCmd(a *app) *cobra.Command {
	var (
		recordType, name, value, annotation string
		ttl, priority                       int
		apply                               bool
	)
	cmd := &cobra.Command{
		Use:   "create <domain>",
		Short: "Create a DNS record (preview unless --apply)",
		Long: `Create a DNS record on a domain given by its name (e.g. example.org).

Without --apply nothing is changed: the record that would be created is shown.
--name is relative to the domain: use "www", not "www.example.org"; leave it
empty for the domain itself. --priority is required for MX and SRV records and
refused for other types.`,
		Example: `  alwaysdata record create example.org --type TXT --name _verify --value "token123"
  alwaysdata record create example.org --type MX --value mail.example.org. --priority 10 --apply`,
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
			in := api.RecordInput{Domain: domain.ID, Type: recordType, Name: name, Value: value, TTL: ttl, Annotation: annotation}
			if cmd.Flags().Changed("priority") {
				in.Priority = &priority
			}
			if err := ValidateCreate(in, domain.Name); err != nil {
				return err
			}
			if !apply {
				return RenderPreview(a.out, BuildCreatePreview(in), a.asJSON)
			}
			rec, err := client.CreateRecord(in)
			if err != nil {
				return err
			}
			return RenderRecord(a.out, rec, a.asJSON)
		},
	}
	f := cmd.Flags()
	f.StringVar(&recordType, "type", "", "record type: A, AAAA, ALIAS, CAA, CNAME, DS, MX, NS, PTR, SOA, SRV, TXT")
	f.StringVar(&name, "name", "", "record name relative to the domain (empty for the domain itself)")
	f.StringVar(&value, "value", "", "record value")
	f.IntVar(&ttl, "ttl", 300, "time to live, in seconds")
	f.IntVar(&priority, "priority", 0, "priority (MX and SRV only)")
	f.StringVar(&annotation, "annotation", "", "free-form note")
	f.BoolVar(&apply, "apply", false, applyHelp)
	cmd.MarkFlagRequired("type")
	cmd.MarkFlagRequired("value")
	return cmd
}

func newRecordUpdateCmd(a *app) *cobra.Command {
	var (
		value, annotation string
		ttl, priority     int
		apply             bool
	)
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a DNS record (preview unless --apply)",
		Long: `Update the value, ttl, priority or annotation of a DNS record, given by its
numeric id (see "alwaysdata record list"). Only the flags you pass are changed.

Without --apply nothing is changed: a before/after preview is shown.
System records (not user-defined, such as SOA) cannot be modified. To change
a record's type or name, create a new record instead.`,
		Example: `  alwaysdata record update 123456 --ttl 600
  alwaysdata record update 123456 --value "new value" --apply`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return api.UsageErrorf("record id must be a number, got %q", args[0])
			}
			var patch api.RecordPatch
			flags := cmd.Flags()
			if flags.Changed("value") {
				patch.Value = &value
			}
			if flags.Changed("ttl") {
				patch.TTL = &ttl
			}
			if flags.Changed("priority") {
				patch.Priority = &priority
			}
			if flags.Changed("annotation") {
				patch.Annotation = &annotation
			}

			client, err := a.client()
			if err != nil {
				return err
			}
			current, err := client.GetRecord(id)
			if err != nil {
				return err
			}
			if err := ValidatePatch(patch, current); err != nil {
				return err
			}
			if !apply {
				return RenderPreview(a.out, BuildUpdatePreview(current, patch), a.asJSON)
			}
			rec, err := client.UpdateRecord(id, patch)
			if err != nil {
				return err
			}
			return RenderRecord(a.out, rec, a.asJSON)
		},
	}
	f := cmd.Flags()
	f.StringVar(&value, "value", "", "new value")
	f.IntVar(&ttl, "ttl", 0, "new time to live, in seconds")
	f.IntVar(&priority, "priority", 0, "new priority (MX and SRV only)")
	f.StringVar(&annotation, "annotation", "", "new note")
	f.BoolVar(&apply, "apply", false, applyHelp)
	return cmd
}
