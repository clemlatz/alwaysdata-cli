// Package api contient le client HTTP de l'API alwaysdata et ses ressources.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.alwaysdata.com/v1"

type Client struct {
	baseURL string
	apiKey  string
	account string
	http    *http.Client
}

func New(baseURL, apiKey, account string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, account: account, http: &http.Client{Timeout: 30 * time.Second}}
}

// Do envoie une requête. body est encodé en JSON s'il n'est pas nil ;
// out reçoit la réponse décodée s'il n'est pas nil et si la réponse a un corps.
func (c *Client) Do(method, path string, query url.Values, body any, out any) error {
	_, err := c.do(method, path, query, body, out)
	return err
}

// do renvoie aussi les en-têtes de réponse (utile pour Location).
func (c *Client) do(method, path string, query url.Values, body any, out any) (http.Header, error) {
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return nil, err
	}
	user := c.apiKey
	if c.account != "" {
		user += " account=" + c.account
	}
	req.SetBasicAuth(user, "")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &Error{Kind: KindAPI, Message: fmt.Sprintf("requête impossible : %v", err)}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return resp.Header, errorFromResponse(resp.StatusCode, raw, c.apiKey)
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.Header, &Error{Kind: KindAPI, Status: resp.StatusCode, Message: fmt.Sprintf("réponse illisible : %v", err)}
		}
	}
	return resp.Header, nil
}

// idFromLocation lit l'identifiant d'une ressource créée dans l'en-tête Location.
func idFromLocation(header http.Header) (int, error) {
	location := strings.TrimRight(header.Get("Location"), "/")
	id, err := strconv.Atoi(location[strings.LastIndex(location, "/")+1:])
	if err != nil {
		return 0, &Error{Kind: KindAPI, Message: "création réussie mais identifiant introuvable dans la réponse"}
	}
	return id, nil
}

func errorFromResponse(status int, raw []byte, apiKey string) *Error {
	kind := KindAPI
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		kind = KindAuth
	case http.StatusNotFound:
		kind = KindNotFound
	}
	msg := strings.TrimSpace(string(raw))
	if msg == "" {
		msg = http.StatusText(status)
	}
	// Seul le corps reçu est masqué, pas le texte ajouté ensuite.
	body := &Error{Message: msg}
	redact(body, apiKey)
	message := fmt.Sprintf("API alwaysdata (%d) : %s", status, body.Message)
	if kind == KindAuth {
		message += " — check the API key (`ad auth login` or ALWAYSDATA_API_KEY); if the token belongs to another account or customer, also set the account (`ad auth login --account` or ALWAYSDATA_ACCOUNT)"
	}
	return &Error{Kind: kind, Status: status, Message: message}
}
