// Package cli contient les commandes, la validation des entrées et le rendu.
package cli

import (
	"regexp"
	"strings"

	"alwaysdata-cli/internal/api"
)

var recordTypes = []string{"A", "AAAA", "ALIAS", "CAA", "CNAME", "DS", "MX", "NS", "PTR", "SOA", "SRV", "TXT"}

var nameChars = regexp.MustCompile(`^[a-z0-9_.-]*$`)

func isKnownType(t string) bool {
	for _, known := range recordTypes {
		if t == known {
			return true
		}
	}
	return false
}

func takesPriority(t string) bool { return t == "MX" || t == "SRV" }

// ValidateCreate vérifie un enregistrement à créer pour le domaine domainName.
func ValidateCreate(in api.RecordInput, domainName string) error {
	if !isKnownType(in.Type) {
		return api.UsageErrorf("type %q inconnu ; types acceptés : %s", in.Type, strings.Join(recordTypes, ", "))
	}
	if !nameChars.MatchString(in.Name) {
		return api.UsageErrorf("name %q invalide : uniquement a-z, 0-9, '-', '_' et '.'", in.Name)
	}
	name := strings.TrimSuffix(in.Name, ".") // "www.example.org." est le même nom que "www.example.org"
	if name == domainName || strings.HasSuffix(name, "."+domainName) {
		return api.UsageErrorf("name %q contient le nom du domaine ; retirez le suffixe %q (ex. --name www)", in.Name, "."+domainName)
	}
	if in.Value == "" {
		return api.UsageErrorf("value est obligatoire")
	}
	if in.TTL <= 0 {
		return api.UsageErrorf("ttl doit être un nombre de secondes strictement positif")
	}
	if takesPriority(in.Type) && in.Priority == nil {
		return api.UsageErrorf("priority est obligatoire pour un enregistrement %s", in.Type)
	}
	if !takesPriority(in.Type) && in.Priority != nil {
		return api.UsageErrorf("priority n'est valable que pour MX et SRV, pas pour %s", in.Type)
	}
	return nil
}

// ValidatePatch vérifie une modification de l'enregistrement current.
func ValidatePatch(p api.RecordPatch, current api.Record) error {
	if p.Value == nil && p.TTL == nil && p.Priority == nil && p.Annotation == nil {
		return api.UsageErrorf("rien à modifier : indiquez --value, --ttl, --priority ou --annotation")
	}
	if !current.IsUserDefined {
		return api.UsageErrorf("l'enregistrement %d est un enregistrement système : modification refusée", current.ID)
	}
	if p.TTL != nil && *p.TTL <= 0 {
		return api.UsageErrorf("ttl doit être un nombre de secondes strictement positif")
	}
	if p.Priority != nil && !takesPriority(current.Type) {
		return api.UsageErrorf("priority n'est valable que pour MX et SRV, pas pour %s", current.Type)
	}
	return nil
}
