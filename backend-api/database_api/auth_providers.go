// auth_providers.go: the outside accounts people can sign in to RiftFit with.
//
// A RiftFit account (users) can have one identity per provider
// (user_identities), so someone can sign in with Google or Discord and land on
// the same account. Neither provider says which Riot account you own; that is
// proved separately by the summoner-icon claim in auth_routes.go.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// identity is who an outside provider says signed in.
type identity struct {
	Provider string
	ID       string // stable id at the provider (Discord user id, Google "sub")
	Name     string
	Avatar   string
}

type oauthProvider struct {
	Name         string // "google", "discord": also the URL segment
	Label        string // shown on the site
	ClientID     string
	ClientSecret string
	AuthorizeURL string
	TokenURL     string
	Scope        string
	// fetch reads who signed in, given an access token.
	fetch func(c *http.Client, accessToken string) (identity, error)
}

func (p *oauthProvider) enabled() bool { return p != nil && p.ClientID != "" && p.ClientSecret != "" }

func discordProvider(id, secret, apiBase string) *oauthProvider {
	return &oauthProvider{
		Name: "discord", Label: "Discord",
		ClientID: id, ClientSecret: secret,
		AuthorizeURL: "https://discord.com/oauth2/authorize",
		TokenURL:     apiBase + "/oauth2/token",
		Scope:        "identify",
		fetch: func(c *http.Client, tok string) (identity, error) {
			var u struct {
				ID         string  `json:"id"`
				Username   string  `json:"username"`
				GlobalName *string `json:"global_name"`
				Avatar     *string `json:"avatar"`
			}
			if err := getJSON(c, apiBase+"/users/@me", tok, &u); err != nil {
				return identity{}, err
			}
			id := identity{Provider: "discord", ID: u.ID, Name: u.Username}
			if u.GlobalName != nil && *u.GlobalName != "" {
				id.Name = *u.GlobalName
			}
			if u.Avatar != nil && *u.Avatar != "" {
				id.Avatar = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png?size=64", u.ID, *u.Avatar)
			}
			return id, nil
		},
	}
}

func googleProvider(id, secret, tokenURL, userinfoURL string) *oauthProvider {
	return &oauthProvider{
		Name: "google", Label: "Google",
		ClientID: id, ClientSecret: secret,
		AuthorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:     tokenURL,
		Scope:        "openid profile", // no email: we don't need it
		fetch: func(c *http.Client, tok string) (identity, error) {
			var u struct {
				Sub     string `json:"sub"`
				Name    string `json:"name"`
				Picture string `json:"picture"`
			}
			if err := getJSON(c, userinfoURL, tok, &u); err != nil {
				return identity{}, err
			}
			return identity{Provider: "google", ID: u.Sub, Name: u.Name, Avatar: u.Picture}, nil
		},
	}
}

// authorizeURL is where the browser goes to sign in at the provider.
func (p *oauthProvider) authorizeURL(redirectURI, state string) string {
	q := url.Values{
		"client_id":     {p.ClientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {p.Scope},
		"state":         {state},
	}
	return p.AuthorizeURL + "?" + q.Encode()
}

// identify trades the sign-in code for an access token and reads who signed in.
func (p *oauthProvider) identify(c *http.Client, redirectURI, code string) (identity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {p.ClientID},
		"client_secret": {p.ClientSecret},
	}
	resp, err := c.PostForm(p.TokenURL, form)
	if err != nil {
		return identity{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return identity{}, fmt.Errorf("%s token exchange: %d %s", p.Name, resp.StatusCode, b)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return identity{}, err
	}
	id, err := p.fetch(c, tok.AccessToken)
	if err != nil {
		return id, err
	}
	if id.ID == "" {
		return id, fmt.Errorf("%s returned no user id", p.Name)
	}
	return id, nil
}

func getJSON(c *http.Client, u, bearer string, out any) error {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(u + ": " + resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
