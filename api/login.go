package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func token() string          { return base64.RawURLEncoding.EncodeToString(randBytes(32)) }
func randBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func (s server) vault() cipher.AEAD {
	block, _ := aes.NewCipher(s.key)
	aead, _ := cipher.NewGCMWithRandomNonce(block)
	return aead
}

func validIssuer(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

// Bootstrap is local only and stops working after the first employee exists.
func (s server) bootstrap(ctx context.Context) error {
	issuer, client, secret, subject := os.Getenv("ISSUER"), os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET"), os.Getenv("ADMIN_SUB")
	if !validIssuer(issuer) || client == "" || secret == "" || subject == "" {
		return errors.New("missing identity settings")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, "insert into identity_config(issuer,client,secret) values($1,$2,$3)", issuer, client, s.vault().Seal(nil, nil, []byte(secret), []byte("oidc")))
	if err != nil {
		return err
	}
	var id int
	err = tx.QueryRow(ctx, `insert into employees(name,initials,title,email,role_id,subject)
 select 'Administrator','IT','IT','',id,$1 from roles where privileged and not exists(select from employees) returning id`, subject).Scan(&id)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type loginProvider struct {
	oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func (s server) provider(ctx context.Context) (loginProvider, error) {
	var issuer, client string
	var encrypted []byte
	err := s.db.QueryRow(ctx, "select issuer,client,secret from identity_config").Scan(&issuer, &client, &encrypted)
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

func (s server) login(w http.ResponseWriter, r *http.Request) {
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

func (s server) callback(w http.ResponseWriter, r *http.Request) {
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
	tag, err := s.db.Exec(ctx, `insert into sessions select $1,e.id,now()+interval '8 hours'
 from employees e join roles r on r.id=e.role_id cross join identity_config i
 where subject=$2 and e.active and r.active and issuer=$3 and client=$4`, digest(session), id.Subject, id.Issuer, p.ClientID)
	if err != nil || tag.RowsAffected() != 1 {
		report(w, forbidden)
		return
	}
	cookie(w, "survey", session, 28800)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
