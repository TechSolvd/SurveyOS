// Package auth verifies employee identity with Kinde.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type Kinde struct {
	Issuer, ClientID, Secret, Callback string
}

func (k Kinde) urls() (*url.URL, *url.URL, error) {
	u, err := url.Parse(k.Issuer)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || k.ClientID == "" || k.Secret == "" || k.Callback == "" {
		return nil, nil, errors.New("missing or invalid Kinde configuration")
	}
	callback, err := url.Parse(k.Callback)
	if err != nil || callback.Host == "" || callback.User != nil || callback.Fragment != "" {
		return nil, nil, errors.New("invalid Kinde callback")
	}

	local := callback.Scheme == "http" && (callback.Hostname() == "localhost" || callback.Hostname() == "127.0.0.1")
	if callback.Scheme != "https" && !local {
		return nil, nil, errors.New("Kinde callback requires HTTPS")
	}
	return u, callback, nil
}

func (k Kinde) LogoutURL() (string, error) {
	issuer, callback, err := k.urls()
	if err != nil {
		return "", err
	}
	home := callback.ResolveReference(&url.URL{Path: "/"})
	logout := issuer.ResolveReference(&url.URL{Path: "/logout"})
	logout.RawQuery = url.Values{"redirect": {home.String()}}.Encode()
	return logout.String(), nil
}

func (k Kinde) client(ctx context.Context) (*oidc.Provider, *oauth2.Config, error) {
	if _, _, err := k.urls(); err != nil {
		return nil, nil, err
	}
	provider, err := oidc.NewProvider(ctx, k.Issuer)
	if err != nil {
		return nil, nil, err
	}
	return provider, &oauth2.Config{
		ClientID:     k.ClientID,
		ClientSecret: k.Secret,
		RedirectURL:  k.Callback,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID},
	}, nil
}

func (k Kinde) Login(ctx context.Context) (string, string, error) {
	_, client, err := k.client(ctx)
	if err != nil {
		return "", "", err
	}
	state := rand.Text()
	return client.AuthCodeURL(state, oidc.Nonce(state)), state, nil
}

func (k Kinde) Subject(ctx context.Context, code, state string) (string, error) {
	provider, client, err := k.client(ctx)
	if err != nil {
		return "", err
	}
	token, err := client.Exchange(ctx, code)
	if err != nil {
		return "", err
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := provider.Verifier(&oidc.Config{ClientID: k.ClientID}).Verify(ctx, raw)
	if err != nil {
		return "", err
	}
	if state == "" || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(state)) != 1 || id.Subject == "" {
		return "", errors.New("invalid login")
	}
	return id.Subject, nil
}
