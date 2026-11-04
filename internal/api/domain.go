package api

import (
	"fmt"
	"strings"
)

type Domain struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c *Client) ListDomains() ([]Domain, error) {
	var domains []Domain
	if err := c.Do("GET", "/domain/", nil, nil, &domains); err != nil {
		return nil, err
	}
	return domains, nil
}

// ResolveDomain retrouve un domaine par son nom (sans tenir compte de la casse).
// Un nom inconnu donne une erreur qui liste les domaines du compte.
func (c *Client) ResolveDomain(name string) (Domain, error) {
	domains, err := c.ListDomains()
	if err != nil {
		return Domain{}, err
	}

	var matches []Domain
	var names []string
	for _, d := range domains {
		names = append(names, d.Name)
		if strings.EqualFold(d.Name, name) {
			matches = append(matches, d)
		}
	}

	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return Domain{}, &Error{Kind: KindNotFound, Message: fmt.Sprintf("domaine %q introuvable ; domaines du compte : %s", name, strings.Join(names, ", "))}
	default:
		return Domain{}, usageErrorf("le nom %q correspond à plusieurs domaines", name)
	}
}
