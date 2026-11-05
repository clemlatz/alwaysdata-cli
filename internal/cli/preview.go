package cli

import "alwaysdata-cli/internal/api"

// Preview décrit ce qu'une écriture ferait, sans l'avoir faite.
type Preview struct {
	DryRun bool        `json:"dry_run"`
	Action string      `json:"action"`
	Before *api.Record `json:"before"`
	After  api.Record  `json:"after"`
}

func BuildCreatePreview(in api.RecordInput) Preview {
	after := api.Record{
		Domain: api.DomainRef(in.Domain), Type: in.Type, Name: in.Name, Value: in.Value,
		Priority: in.Priority, TTL: in.TTL, Annotation: in.Annotation,
		IsUserDefined: true, IsActive: true,
	}
	return Preview{DryRun: true, Action: "create", After: after}
}

func BuildUpdatePreview(current api.Record, p api.RecordPatch) Preview {
	after := current
	if p.Value != nil {
		after.Value = *p.Value
	}
	if p.TTL != nil {
		after.TTL = *p.TTL
	}
	if p.Priority != nil {
		after.Priority = p.Priority
	}
	if p.Annotation != nil {
		after.Annotation = *p.Annotation
	}
	return Preview{DryRun: true, Action: "update", Before: &current, After: after}
}
