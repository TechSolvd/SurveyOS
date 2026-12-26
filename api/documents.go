package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type (
	storageForm struct {
		ID, Revision                             int
		Endpoint, Bucket, Region, Access, Secret string
		Active                                   bool
	}
	bucket struct {
		client *minio.Client
		name   string
	}
)

func connect(f storageForm) (bucket, error) {
	client, err := minio.New(f.Endpoint, &minio.Options{Creds: credentials.NewStaticV4(f.Access, f.Secret, ""), Secure: true, Region: f.Region})
	return bucket{client, f.Bucket}, err
}

func (s server) storage(q request, f storageForm) (int, error) {
	ctx, cancel := context.WithTimeout(q, 10*time.Second)
	defer cancel()
	if f.Access == "" || f.Secret == "" {
		return 0, invalid("Supply both storage credentials.")
	}
	b, err := connect(f)
	if err != nil {
		return 0, invalid("Check the storage endpoint.")
	}
	ok, err := b.client.BucketExists(ctx, b.name)
	if err != nil || !ok {
		return 0, invalid("Cannot access this bucket. Check endpoint and credentials.")
	}
	plain, err := json.Marshal([]string{f.Access, f.Secret})
	if err != nil {
		return 0, err
	}
	encrypted := s.vault().Seal(nil, nil, plain, []byte(f.Endpoint+"/"+f.Bucket))
	if f.Active {
		if err = q.exec("update storage set active=false where active"); err != nil {
			return 0, err
		}
	}
	// Endpoints are immutable. Existing versions continue to use the original bucket.
	if f.ID == 0 {
		err = q.row("insert into storage(endpoint,bucket,region,credentials,active) values($1,$2,$3,$4,$5) returning id", f.Endpoint, f.Bucket, f.Region, encrypted, f.Active).Scan(&f.ID)
	} else {
		err = q.row(`update storage set credentials=$1,active=active or $2,revision=revision+1
 where id=$3 and endpoint=$4 and bucket=$5 and revision=$6 returning id`, encrypted, f.Active, f.ID, f.Endpoint, f.Bucket, f.Revision).Scan(&f.ID)
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.audit("Storage credentials validated", map[string]any{"provider": f.ID, "activate": f.Active})
}

func (s server) bucket(q request, id int) (bucket, int, error) {
	var f storageForm
	var encrypted []byte
	err := q.row("select id,endpoint,bucket,region,credentials from storage where ($1=0 and active) or id=$1", id).Scan(&f.ID, &f.Endpoint, &f.Bucket, &f.Region, &encrypted)
	if err != nil {
		return bucket{}, 0, invalid("Configure active document storage first.")
	}
	plain, err := s.vault().Open(nil, nil, encrypted, []byte(f.Endpoint+"/"+f.Bucket))
	if err != nil {
		return bucket{}, 0, err
	}
	var keys [2]string
	if err = json.Unmarshal(plain, &keys); err != nil {
		return bucket{}, 0, err
	}
	f.Access, f.Secret = keys[0], keys[1]
	b, err := connect(f)
	return b, f.ID, err
}

func (q request) fileAccess(category string) bool {
	if category == "Billing" {
		return q.can("accounting") || q.can("invoicing")
	}
	return q.can("operations")
}

const fileLimit = 32 << 20

func validFile(name string, data []byte) bool {
	if len(data) == 0 || len(data) > fileLimit {
		return false
	}
	kind, _, _ := mime.ParseMediaType(http.DetectContentType(data))
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return kind == "application/pdf"
	case ".png":
		return kind == "image/png"
	case ".jpg", ".jpeg":
		return kind == "image/jpeg"
	case ".txt", ".csv":
		return kind == "text/plain"
	case ".dwg":
		return bytes.HasPrefix(data, []byte("AC10"))
	}
	return false
}

func scan(ctx context.Context, data []byte) bool {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "clamdscan", "--stream", "-")
	cmd.Stdin = bytes.NewReader(data)
	return cmd.Run() == nil
}

func (s server) upload(q request) (any, error) {
	p, err := q.project()
	if err != nil {
		return nil, err
	}
	category := q.r.URL.Query().Get("category")
	if !q.fileAccess(category) {
		return nil, forbidden
	}
	if p.Archived || p.Held && category != "Billing" {
		return nil, conflict
	}
	name := filepath.Base(q.r.URL.Query().Get("name"))
	data, err := io.ReadAll(io.LimitReader(q.r.Body, fileLimit+1))
	if err != nil || !validFile(name, data) {
		return nil, invalid("Use a valid PDF, PNG, JPEG, TXT, CSV or DWG up to 32 MiB.")
	}
	sum := sha256.Sum256(data)
	var existing int
	err = q.row(`select coalesce((select id from documents where project=$1 and category=$2 and name=$3 and checksum=$4
 and created>now()-interval '24 hours' order by id desc limit 1),0)`, p.ID, category, name, sum[:]).Scan(&existing)
	if err != nil || existing != 0 {
		return existing, err
	}
	b, provider, err := s.bucket(q, 0)
	if err != nil {
		return nil, err
	}
	key := token()
	source, _ := strconv.Atoi(q.r.URL.Query().Get("source"))
	proposal, _ := strconv.Atoi(q.r.URL.Query().Get("proposal"))
	var id int
	err = q.row(`insert into documents(project,category,name,version,storage,object_key,checksum,actor,source,proposal,visible)
 select $1,$2,$3,coalesce(max(version),0)+1,$4,$5,$6,$7,nullif($8,0),nullif($9,0),$10 from documents
 where project=$1 and category=$2 and name=$3 returning id`, p.ID, category, name, provider, key, sum[:], q.ID, source, proposal, q.r.URL.Query().Get("visible") == "true").Scan(&id)
	if err != nil {
		return nil, err
	}
	_, err = b.client.PutObject(q, b.name, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: "application/octet-stream", NumThreads: 1})
	if err != nil {
		return nil, err
	}
	if scan(q, data) {
		err = q.exec("update documents set verified=true where id=$1", id)
	}
	return id, err
}

type attachment struct {
	name string
	data []byte
}

func (s server) download(q request) (any, error) {
	p, err := q.project()
	if err != nil {
		return nil, err
	}
	var key, category, name string
	var provider int
	var verified bool
	var checksum []byte
	id, _ := strconv.Atoi(chi.URLParam(q.r, "file"))
	err = q.row("select category,name,storage,object_key,verified,checksum from documents where project=$1 and id=$2", p.ID, id).Scan(&category, &name, &provider, &key, &verified, &checksum)
	if err != nil || !q.fileAccess(category) {
		return nil, forbidden
	}
	if !verified && q.r.Method == "GET" {
		return nil, forbidden
	}
	b, _, err := s.bucket(q, provider)
	if err != nil {
		return nil, err
	}
	obj, err := b.client.GetObject(q, b.name, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = obj.Close() }()
	data, err := io.ReadAll(io.LimitReader(obj, fileLimit+1))
	sum := sha256.Sum256(data)
	if err != nil || !bytes.Equal(sum[:], checksum) || !validFile(name, data) {
		return nil, invalid("File verification failed.")
	}
	if q.r.Method == "POST" {
		if !scan(q, data) {
			return nil, invalid("Scan unsuccessful. File remains quarantined.")
		}
		return id, q.exec("update documents set verified=true where id=$1", id)
	}
	return attachment{name, data}, nil
}

func (file attachment) write(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.name}))
	w.Header().Set("Content-Length", fmt.Sprint(len(file.data)))
	_, _ = w.Write(file.data)
}

func (s server) documentRoutes(r chi.Router) {
	r.Get("/storage", s.handle("application", func(q request) (any, error) {
		return q.list("select id,endpoint,bucket,region,active,revision from storage")
	}))
	r.Post("/storage", s.handle("application", save(s.storage)))
	r.Get("/projects/{id}/documents", s.handle("", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.list(`select id,name,category,version,verified,created,source,proposal,visible from documents where project=$1 and
 (case when category='Billing' then $2::boolean else $3::boolean end) order by id desc`, p.ID, q.fileAccess("Billing"), q.fileAccess("Project"))
	}))
	r.Post("/projects/{id}/documents", s.handle("", s.upload))
	r.Get("/projects/{id}/documents/{file}", s.handle("", s.download))
	r.Post("/projects/{id}/documents/{file}/scan", s.handle("", s.download))
}
