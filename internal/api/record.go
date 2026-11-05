package api

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DomainLink est la référence à un domaine telle que l'API la renvoie :
// {"href": "/v1/domain/<id>/"}.
type DomainLink struct {
	Href string `json:"href"`
}

func DomainRef(id int) DomainLink {
	return DomainLink{Href: fmt.Sprintf("/v1/domain/%d/", id)}
}

// ID extrait l'identifiant du domaine du lien (0 si le lien est illisible).
func (l DomainLink) ID() int {
	trimmed := strings.Trim(l.Href, "/")
	id, err := strconv.Atoi(trimmed[strings.LastIndex(trimmed, "/")+1:])
	if err != nil {
		return 0
	}
	return id
}

type Record struct {
	ID            int        `json:"id"`
	Domain        DomainLink `json:"domain"`
	Type          string     `json:"type"`
	Name          string     `json:"name"`
	Value         string     `json:"value"`
	Priority      *int       `json:"priority"`
	TTL           int        `json:"ttl"`
	Annotation    string     `json:"annotation"`
	IsUserDefined bool       `json:"is_user_defined"`
	IsActive      bool       `json:"is_active"`
}

// RecordInput décrit un enregistrement à créer.
type RecordInput struct {
	Domain     int    `json:"domain"`
	Type       string `json:"type"`
	Name       string `json:"name"`
	Value      string `json:"value"`
	Priority   *int   `json:"priority,omitempty"`
	TTL        int    `json:"ttl"`
	Annotation string `json:"annotation,omitempty"`
}

// RecordPatch décrit une modification : seuls les champs non nil sont envoyés.
type RecordPatch struct {
	Value      *string `json:"value,omitempty"`
	TTL        *int    `json:"ttl,omitempty"`
	Priority   *int    `json:"priority,omitempty"`
	Annotation *string `json:"annotation,omitempty"`
}

func recordPath(id int) string { return fmt.Sprintf("/record/%d/", id) }

// ListRecords renvoie les enregistrements d'un domaine. Le filtre est demandé
// au serveur puis revérifié ici, au cas où l'API l'ignorerait.
func (c *Client) ListRecords(domainID int) ([]Record, error) {
	var all []Record
	query := url.Values{"domain": {strconv.Itoa(domainID)}}
	if err := c.Do("GET", "/record/", query, nil, &all); err != nil {
		return nil, err
	}
	var recs []Record
	for _, r := range all {
		if r.Domain.ID() == domainID {
			recs = append(recs, r)
		}
	}
	return recs, nil
}

func (c *Client) GetRecord(id int) (Record, error) {
	var rec Record
	if err := c.Do("GET", recordPath(id), nil, nil, &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// CreateRecord crée l'enregistrement puis le relit. L'identifiant vient du
// corps de la réponse ou, à défaut, de l'en-tête Location.
func (c *Client) CreateRecord(in RecordInput) (Record, error) {
	var created Record
	header, err := c.do("POST", "/record/", nil, in, &created)
	if err != nil {
		return Record{}, err
	}
	if created.ID != 0 {
		return created, nil
	}
	location := strings.TrimRight(header.Get("Location"), "/")
	id, convErr := strconv.Atoi(location[strings.LastIndex(location, "/")+1:])
	if convErr != nil {
		return Record{}, &Error{Kind: KindAPI, Message: "création réussie mais identifiant introuvable dans la réponse"}
	}
	return c.GetRecord(id)
}

// UpdateRecord modifie l'enregistrement puis le relit.
func (c *Client) UpdateRecord(id int, p RecordPatch) (Record, error) {
	if err := c.Do("PATCH", recordPath(id), nil, p, nil); err != nil {
		return Record{}, err
	}
	return c.GetRecord(id)
}
