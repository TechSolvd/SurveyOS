package handler

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/TechSolvd/SurveyOS/api/internal/config"
	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

func token() string          { return base64.RawURLEncoding.EncodeToString(randBytes(32)) }
func randBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func (s Server) vault() cipher.AEAD {
	block, _ := aes.NewCipher(s.key)
	aead, _ := cipher.NewGCMWithRandomNonce(block)
	return aead
}

func validIssuer(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

// Bootstrap is local only and stops working after the first employee exists.
func (s Server) Bootstrap(ctx context.Context, cfg config.Bootstrap) error {
	issuer, client, secret, subject := cfg.Issuer, cfg.Client, cfg.Secret, cfg.Subject
	if !validIssuer(issuer) || client == "" || secret == "" || subject == "" {
		return errors.New("missing identity settings")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	err = repository.New(tx).ConfigureIdentity(ctx, repository.ConfigureIdentityParams{
		Issuer: issuer,
		Client: client,
		Secret: s.vault().Seal(nil, nil, []byte(secret), []byte("oidc")),
	})
	if err != nil {
		return err
	}
	_, err = repository.New(tx).BootstrapAdministrator(ctx, subject)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type loginProvider struct {
	oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func (s Server) provider(ctx context.Context) (loginProvider, error) {
	var issuer, client string
	var encrypted []byte
	row, err := repository.New(s.db).GetIdentity(ctx)
	issuer = row.Issuer
	client = row.Client
	encrypted = row.Secret
	if err != nil {
		return loginProvider{}, err
	}
	secret, err := s.vault().Open(nil, nil, encrypted, []byte("oidc"))
	if err != nil {
		return loginProvider{}, err
	}
	p, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return loginProvider{}, err
	}
	return loginProvider{oauth2.Config{ClientID: client, ClientSecret: string(secret), Endpoint: p.Endpoint(), RedirectURL: s.origin + "/callback", Scopes: []string{"openid", "profile"}}, p.Verifier(&oidc.Config{ClientID: client})}, nil
}

func cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-" + name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}

func (s Server) login(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	p, err := s.provider(ctx)
	if err != nil {
		http.Error(w, "Identity provider unavailable", http.StatusServiceUnavailable)
		return
	}
	verifier := oauth2.GenerateVerifier()
	cookie(w, "login", verifier, 600)
	state := base64.RawURLEncoding.EncodeToString(digest("state" + verifier))
	http.Redirect(w, r, p.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(state)), http.StatusFound)
}

func (s Server) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("__Host-login")
	cookie(w, "login", "", -1)
	if err != nil {
		report(w, forbidden)
		return
	}
	state := base64.RawURLEncoding.EncodeToString(digest("state" + c.Value))
	if r.URL.Query().Get("state") != state {
		report(w, forbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	p, err := s.provider(ctx)
	if err != nil {
		report(w, err)
		return
	}
	t, err := p.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(c.Value))
	if err != nil {
		report(w, forbidden)
		return
	}
	raw, _ := t.Extra("id_token").(string)
	id, err := p.verifier.Verify(ctx, raw)
	var claims struct {
		AMR []string `json:"amr"`
	}
	if err != nil || id.Nonce != state || id.Claims(&claims) != nil || !slices.Contains(claims.AMR, "mfa") {
		report(w, forbidden)
		return
	}
	session := token()
	// A subject is meaningful only within its issuer.
	tag, err := repository.New(s.db).CreateSession(ctx, repository.CreateSessionParams{
		Digest:  digest(session),
		Subject: id.Subject,
		Issuer:  id.Issuer,
		Client:  p.ClientID,
	})
	if err != nil || tag != 1 {
		report(w, forbidden)
		return
	}
	cookie(w, "survey", session, 28800)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
