package server

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/TechSolvd/SurveyOS/api/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s server) credentials() (cipher.AEAD, error) {
	if len(s.configKey) != 32 {
		return nil, errors.New("CONFIG_KEY must contain 32 bytes")
	}
	block, err := aes.NewCipher([]byte(s.configKey))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (s server) identity(ctx context.Context) (auth.Kinde, KindeSettings, error) {
	cfg, err := s.queries.Authentication(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.kinde, KindeSettings{
			Issuer:   s.kinde.Issuer,
			Client:   s.kinde.ClientID,
			Callback: s.kinde.Callback,
			Hours:    8,
		}, nil
	}
	if err != nil {
		return auth.Kinde{}, KindeSettings{}, err
	}
	box, err := s.credentials()
	if err != nil {
		return auth.Kinde{}, KindeSettings{}, err
	}
	secret, err := box.Open(nil, nil, cfg.Secret, []byte(cfg.Issuer))
	if err != nil {
		return auth.Kinde{}, KindeSettings{}, err
	}
	return auth.Kinde{
		Issuer:   cfg.Issuer,
		ClientID: cfg.ClientID,
		Callback: cfg.Callback,
		Secret:   string(secret),
	}, KindeSettings{Issuer: cfg.Issuer, Client: cfg.ClientID, Callback: cfg.Callback, Hours: int(cfg.SessionHours), Version: int(cfg.Version)}, nil
}

func (s server) Configuration(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.employee(w, r, "application"); !ok {
		return
	}
	_, settings, err := s.identity(r.Context())
	if err != nil {
		http.Error(w, "Identity configuration unavailable", http.StatusInternalServerError)
		return
	}
	providers, err := s.queries.Providers(r.Context())
	if err != nil {
		http.Error(w, "Storage settings unavailable", http.StatusInternalServerError)
		return
	}
	result := Configuration{Kinde: settings, Providers: []Provider{}}
	for _, p := range providers {
		result.Providers = append(result.Providers, Provider{
			Id:       int(p.ID),
			Endpoint: p.Endpoint,
			Region:   p.Region,
			Bucket:   p.Bucket,
			Version:  int(p.Version),
			Active:   p.Active,
		})
	}
	respond(w, result)
}

func (s server) ConfigureKinde(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "application")
	if !ok {
		return
	}
	var p KindeSettings
	if !read(w, r, &p) {
		return
	}
	ctx := r.Context()
	k, current, err := s.identity(ctx)
	// Employee subjects are scoped to this Kinde issuer.
	if err != nil || p.Issuer != current.Issuer || p.Version != current.Version || p.Hours < 1 || p.Hours > 2147483647 {
		http.Error(w, "Check Kinde settings", http.StatusConflict)
		return
	}
	if p.Secret != "" {
		k.Secret = p.Secret
	}
	k.Callback = p.Callback
	k.ClientID = p.Client
	if _, _, err = k.Login(ctx); err != nil {
		http.Error(w, "Kinde unavailable", http.StatusBadRequest)
		return
	}
	box, err := s.credentials()
	if err != nil {
		http.Error(w, "Configuration key required", http.StatusServiceUnavailable)
		return
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	encrypted := box.Seal(nil, nil, []byte(k.Secret), []byte(k.Issuer))
	n, err := q.SaveAuthentication(ctx, database.SaveAuthenticationParams{
		Issuer:       k.Issuer,
		ClientID:     k.ClientID,
		Secret:       encrypted,
		Callback:     k.Callback,
		SessionHours: int32(p.Hours),
		Expected:     int32(p.Version),
	})
	if err != nil || n != 1 || q.RevokeAll(ctx) != nil || q.Audit(ctx, database.AuditParams{
		Actor:   e.ID,
		Action:  "configure Kinde",
		Details: []byte("{}"),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Configuration not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) bucket(p database.StorageProvider) (storage.Bucket, error) {
	box, err := s.credentials()
	if err != nil {
		return storage.Bucket{}, err
	}
	raw, err := box.Open(nil, nil, p.Credentials, []byte(p.Endpoint+"/"+p.Bucket))
	if err != nil {
		return storage.Bucket{}, err
	}
	var keys [2]string
	if err = json.Unmarshal(raw, &keys); err != nil {
		return storage.Bucket{}, err
	}
	return storage.Open(p.Endpoint, p.Region, p.Bucket, keys[0], keys[1])
}

func (s server) SaveStorage(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "application")
	if !ok {
		return
	}
	var p Provider
	if !read(w, r, &p) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	box, err := s.credentials()
	if err != nil {
		http.Error(w, "Configuration key required", http.StatusServiceUnavailable)
		return
	}
	if p.Id != 0 {
		old, err := s.queries.Provider(ctx, int32(p.Id))
		if err != nil || int(old.ID) != p.Id || old.Region != p.Region || old.Endpoint != p.Endpoint || old.Bucket != p.Bucket || int(old.Version) != p.Version {
			http.Error(w, "Reload storage settings", http.StatusConflict)
			return
		}
	}
	bucket, err := storage.Open(p.Endpoint, p.Region, p.Bucket, p.Access, p.Secret)
	if err != nil || bucket.Check(ctx) != nil {
		http.Error(w, "Cannot verify private bucket", http.StatusBadRequest)
		return
	}
	raw, err := json.Marshal([2]string{p.Access, p.Secret})
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusBadRequest)
		return
	}
	encrypted := box.Seal(nil, nil, raw, []byte(p.Endpoint+"/"+p.Bucket))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	id := int32(p.Id)
	if p.Id == 0 {
		id, err = q.AddProvider(ctx, database.AddProviderParams{
			Endpoint:    p.Endpoint,
			Region:      p.Region,
			Bucket:      p.Bucket,
			Credentials: encrypted,
		})
	} else {
		var n int64
		n, err = q.RotateCredentials(ctx, database.RotateCredentialsParams{
			ID:          id,
			Version:     int32(p.Version),
			Credentials: encrypted,
		})
		if n != 1 {
			http.Error(w, "Reload provider", http.StatusConflict)
			return
		}
	}
	if err != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "save storage",
		RecordID: id,
		Details:  []byte("{}"),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Storage not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Activate(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "application")
	if !ok {
		return
	}
	var input Provider
	if !read(w, r, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	provider, err := s.queries.Provider(ctx, int32(input.Id))
	if err != nil || int(provider.ID) != input.Id || int(provider.Version) != input.Version {
		http.Error(w, "Reload provider", http.StatusConflict)
		return
	}
	bucket, err := s.bucket(provider)
	if err != nil || bucket.Check(ctx) != nil {
		http.Error(w, "Cannot verify bucket", http.StatusBadRequest)
		return
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	if q.DeactivateProvider(ctx) != nil {
		http.Error(w, "Storage unavailable", http.StatusInternalServerError)
		return
	}
	n, err := q.ActivateProvider(ctx, database.ActivateProviderParams{ID: provider.ID, Version: provider.Version})
	if err != nil || n != 1 || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "activate storage",
		RecordID: provider.ID,
		Details:  []byte("{}"),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Provider not changed", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
