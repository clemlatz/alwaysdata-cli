package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// Mailbox est une boîte mail. Elle n'a volontairement pas de champ mot de passe :
// ce que l'API renverrait n'est ni lu ni affiché.
type Mailbox struct {
	ID                int        `json:"id"`
	Domain            DomainLink `json:"domain"`
	Name              string     `json:"name"`
	QuotaEnabled      bool       `json:"quota_enabled"`
	QuotaStorage      *float64   `json:"quota_storage"` // en Mo ; l'API renvoie 100.0
	RedirectEnabled   bool       `json:"redirect_enabled"`
	RedirectTo        *string    `json:"redirect_to"`
	RedirectLocalCopy bool       `json:"redirect_local_copy"`
	Annotation        string     `json:"annotation"`
}

// MailboxInput décrit une boîte à créer. Les options absentes ne sont pas
// envoyées : alwaysdata applique alors ses valeurs par défaut.
type MailboxInput struct {
	Domain          int     `json:"domain"`
	Name            string  `json:"name"`
	Password        string  `json:"password"`
	QuotaEnabled    bool    `json:"quota_enabled,omitempty"`
	QuotaStorage    *int    `json:"quota_storage,omitempty"`
	RedirectEnabled bool    `json:"redirect_enabled,omitempty"`
	RedirectTo      *string `json:"redirect_to,omitempty"`
	// Envoyé seulement avec une redirection, et alors même s'il vaut false.
	RedirectLocalCopy bool   `json:"-"`
	Annotation        string `json:"annotation,omitempty"`
}

// MailboxPatch décrit une modification : seuls les champs non nil sont envoyés.
type MailboxPatch struct {
	Password          *string `json:"password,omitempty"`
	QuotaEnabled      *bool   `json:"quota_enabled,omitempty"`
	QuotaStorage      *int    `json:"quota_storage,omitempty"`
	RedirectEnabled   *bool   `json:"redirect_enabled,omitempty"`
	RedirectTo        *string `json:"redirect_to,omitempty"`
	RedirectLocalCopy *bool   `json:"redirect_local_copy,omitempty"`
	Annotation        *string `json:"annotation,omitempty"`
}

func mailboxPath(id int) string { return fmt.Sprintf("/mailbox/%d/", id) }

// ListMailboxes renvoie toutes les boîtes du compte.
func (c *Client) ListMailboxes() ([]Mailbox, error) {
	var boxes []Mailbox
	if err := c.Do("GET", "/mailbox/", nil, nil, &boxes); err != nil {
		return nil, err
	}
	return boxes, nil
}

func (c *Client) GetMailbox(id int) (Mailbox, error) {
	var box Mailbox
	if err := c.Do("GET", mailboxPath(id), nil, nil, &box); err != nil {
		return Mailbox{}, err
	}
	return box, nil
}

// CreateMailbox crée la boîte puis la relit.
func (c *Client) CreateMailbox(in MailboxInput) (Mailbox, error) {
	payload := struct {
		MailboxInput
		RedirectLocalCopy *bool `json:"redirect_local_copy,omitempty"`
	}{MailboxInput: in}
	if in.RedirectEnabled {
		payload.RedirectLocalCopy = &in.RedirectLocalCopy
	}
	var created Mailbox
	header, err := c.do("POST", "/mailbox/", nil, payload, &created)
	if err != nil {
		return Mailbox{}, redact(err, in.Password)
	}
	if created.ID != 0 {
		return created, nil
	}
	id, err := idFromLocation(header)
	if err != nil {
		return Mailbox{}, err
	}
	return c.GetMailbox(id)
}

// UpdateMailbox modifie la boîte puis la relit.
func (c *Client) UpdateMailbox(id int, p MailboxPatch) (Mailbox, error) {
	if err := c.Do("PATCH", mailboxPath(id), nil, p, nil); err != nil {
		if p.Password != nil {
			err = redact(err, *p.Password)
		}
		return Mailbox{}, err
	}
	return c.GetMailbox(id)
}

// redact masque secret dans le message d'erreur : une API peut renvoyer les
// valeurs reçues, telles quelles ou encodées en JSON.
func redact(err error, secret string) error {
	var apiErr *Error
	if secret == "" || !errors.As(err, &apiErr) {
		return err
	}
	forms := []string{secret}
	for _, escapeHTML := range []bool{true, false} {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(escapeHTML)
		if enc.Encode(secret) == nil {
			forms = append(forms, strings.Trim(strings.TrimSpace(buf.String()), `"`))
		}
	}
	for _, form := range forms {
		forms = append(forms, asciiEscape(form))
	}
	for _, form := range forms {
		apiErr.Message = strings.ReplaceAll(apiErr.Message, form, "[redacted]")
	}
	return apiErr
}

// asciiEscape écrit les caractères non ASCII sous la forme \uXXXX.
func asciiEscape(s string) string {
	var b strings.Builder
	for _, unit := range utf16.Encode([]rune(s)) {
		if unit < 0x80 {
			b.WriteRune(rune(unit))
		} else {
			fmt.Fprintf(&b, `\u%04x`, unit)
		}
	}
	return b.String()
}
