package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func documentAccess(e database.CurrentEmployeeRow, job database.GetWorkRow, category string) bool {
	if !officeAccess(e, int(job.OfficeID)) {
		return false
	}
	if job.Work.Stage == "Proposal" && !can(e, "proposals") {
		return false
	}
	switch category {
	case "Billing":
		return can(e, "invoicing") || can(e, "accounting")
	case "Research":
		return can(e, "research")
	case "Proposal evidence":
		return can(e, "proposals")
	case "Project", "Deliverable":
		return can(e, "projects")
	}
	return false
}

func (s server) Documents(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "documents")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	job, err := s.queries.GetWork(ctx, int32(input.Id))
	if err != nil || int(job.Work.ID) != input.Id || !officeAccess(e, int(job.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	rows, err := s.queries.Documents(ctx, database.DocumentsParams{
		WorkID:  job.Work.ID,
		Billing: documentAccess(e, job, "Billing"),
	})
	if err != nil {
		http.Error(w, "Files unavailable", http.StatusInternalServerError)
		return
	}
	result := Files{Files: []DocumentInfo{}, Links: []DocumentLink{}}
	for _, d := range rows {
		if documentAccess(e, job, d.Category) {
			result.Files = append(result.Files, DocumentInfo{
				Visible:  d.CustomerVisible,
				Id:       int(d.ID),
				Name:     d.Name,
				Category: d.Category,
				Uploaded: d.Uploaded.Time.Format(time.RFC3339),
				Version:  int(d.Version),
			})
		}
	}
	if can(e, "research") {
		links, err := s.queries.SourceDocuments(ctx, job.Work.ID)
		if err != nil {
			http.Error(w, "Source links unavailable", http.StatusInternalServerError)
			return
		}
		for _, link := range links {
			result.Links = append(result.Links, DocumentLink{
				Work:     input.Id,
				Document: int(link.DocumentID),
				Source:   int(link.SourceID),
			})
		}
	}
	if can(e, "proposals") {
		links, err := s.queries.ProposalDocuments(ctx, job.Work.ID)
		if err != nil {
			http.Error(w, "Proposal links unavailable", http.StatusInternalServerError)
			return
		}
		for _, link := range links {
			result.Links = append(result.Links, DocumentLink{
				Work:     input.Id,
				Document: int(link.DocumentID),
				Proposal: int(link.ProposalID),
			})
		}
	}
	respond(w, result)
}

const fileLimit = 32 << 20

func validFile(name string, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	kind, _, _ := mime.ParseMediaType(http.DetectContentType(data))
	switch strings.ToLower(path.Ext(name)) {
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

func (s server) scan(ctx context.Context, file io.Reader) error {
	if !s.clamAVEnabled {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "clamdscan", "--stream", "-")
	cmd.Stdin = file
	return cmd.Run()
}

func (s server) Upload(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "documents")
	if !ok {
		return
	}
	// Allow 1 MiB for multipart headers and fields in addition to the file.
	r.Body = http.MaxBytesReader(w, r.Body, fileLimit+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid upload", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File required", http.StatusBadRequest)
		return
	}
	defer func() { _ = file.Close() }()
	if header.Size > fileLimit {
		http.Error(w, "File exceeds 32 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	name := strings.TrimSpace(header.Filename)
	if name == "" || name == "." || name == ".." || path.Base(name) != name || strings.ContainsAny(name, "\\\r\n\x00") || header.Size <= 0 {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	var prefix [512]byte
	n, err := file.ReadAt(prefix[:], 0)
	if (err != nil && err != io.EOF) || !validFile(name, prefix[:n]) {
		http.Error(w, "Unsupported file type", http.StatusUnsupportedMediaType)
		return
	}
	work, err := strconv.ParseInt(r.PostFormValue("work"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid project", http.StatusBadRequest)
		return
	}

	category := r.PostFormValue("category")
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	job, err := q.GetWork(ctx, int32(work))
	if err != nil || int64(job.Work.ID) != work || !documentAccess(e, job, category) || job.Work.Stage == "Archived" {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if job.Work.Stage == "Hold" && (category == "Research" || category == "Deliverable") {
		http.Error(w, "Production is on hold", http.StatusConflict)
		return
	}
	if !reserve(ctx, q, e.ID, "document", r.PostFormValue("key")) {
		http.Error(w, "Duplicate document", http.StatusConflict)
		return
	}
	provider, err := q.CurrentProvider(ctx)
	if err != nil {
		http.Error(w, "Configure storage before uploading", http.StatusServiceUnavailable)
		return
	}
	bucket, err := s.bucket(provider)
	if err != nil || bucket.Check(ctx) != nil {
		http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
		return
	}
	// Scan a separate view so storage reads the same file from byte zero.
	if err := s.scan(ctx, io.NewSectionReader(file, 0, header.Size)); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			http.Error(w, "File rejected by malware scanner", http.StatusBadRequest)
			return
		}
		http.Error(w, "Malware scanner unavailable", http.StatusServiceUnavailable)
		return
	}
	key := "documents/" + rand.Text()
	digest, err := bucket.Put(ctx, key, file, header.Size)
	if err != nil {
		http.Error(w, "Upload verification failed", http.StatusServiceUnavailable)
		return
	}
	_, err = q.SaveDocument(ctx, database.SaveDocumentParams{
		WorkID:     job.Work.ID,
		Category:   category,
		Name:       name,
		ProviderID: provider.ID,
		ObjectKey:  key,
		Checksum:   digest[:],
		EmployeeID: e.ID,
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Document not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Download(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "documents")
	if !ok {
		return
	}
	var input DocumentID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	d, err := s.queries.Document(ctx, int32(input.Id))
	if err != nil || int(d.ID) != input.Id {
		http.Error(w, "File unavailable", http.StatusForbidden)
		return
	}
	job, err := s.queries.GetWork(ctx, d.WorkID)
	if err != nil || !documentAccess(e, job, d.Category) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	provider, err := s.queries.Provider(ctx, d.ProviderID)
	if err != nil {
		http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
		return
	}
	bucket, err := s.bucket(provider)
	if err != nil {
		http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
		return
	}
	// Verify the whole object before sending any bytes to the browser.
	file, err := os.CreateTemp("", "surveyos-download-*")
	if err != nil {
		http.Error(w, "Download unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = file.Close(); _ = os.Remove(file.Name()) }()
	if err = bucket.Read(ctx, d.ObjectKey, d.Checksum, file); err != nil {
		http.Error(w, "Cannot verify file", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.Name}))
	http.ServeContent(w, r, d.Name, d.Uploaded.Time, file)
}

func (s server) LinkDocument(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "documents")
	if !ok {
		return
	}
	var input DocumentLink
	if !read(w, r, &input) {
		return
	}
	if input.Document < 1 || input.Document > 2147483647 || input.Source < 0 || input.Source > 2147483647 || input.Proposal < 0 || input.Proposal > 2147483647 {
		http.Error(w, "Invalid link", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	job, err := s.queries.GetWork(ctx, int32(input.Work))
	if err != nil || int(job.Work.ID) != input.Work || job.Work.Stage == "Archived" {
		http.Error(w, "Invalid work", http.StatusForbidden)
		return
	}
	var n int64
	switch {
	case input.Source != 0 && input.Proposal == 0 && documentAccess(e, job, "Research"):
		n, err = s.queries.LinkSource(ctx, database.LinkSourceParams{
			WorkID:   job.Work.ID,
			ID:       int32(input.Document),
			SourceID: int32(input.Source),
		})
	case input.Proposal != 0 && input.Source == 0 && documentAccess(e, job, "Proposal evidence"):
		n, err = s.queries.LinkProposal(ctx, database.LinkProposalParams{
			WorkID:     job.Work.ID,
			ID:         int32(input.Document),
			ProposalID: int32(input.Proposal),
		})
	default:
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if err != nil || n != 1 {
		http.Error(w, "Check document and link", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
