package server

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/stretchr/testify/require"
)

func TestDocumentAccess(t *testing.T) {
	job := database.GetWorkRow{OfficeID: 1, Work: database.Work{Stage: "Research"}}
	employee := database.CurrentEmployeeRow{Offices: []int32{1}, Permissions: []string{"documents", "projects"}}
	require.True(t, documentAccess(employee, job, "Project"))
	require.False(t, documentAccess(employee, job, "Billing"))
	job.OfficeID = 2
	require.False(t, documentAccess(employee, job, "Project"))
}

func testProviderSwitch(t *testing.T, q *database.Queries) {
	t.Helper()
	ctx := t.Context()
	secret := sha256.Sum256([]byte(rand.Text()))
	s := server{configKey: string(secret[:])}
	box, err := s.credentials()
	require.NoError(t, err)
	var ids []int32
	for _, host := range []string{"one.example.invalid", "two.example.invalid"} {
		encrypted := box.Seal(nil, nil, []byte(`["test","synthetic"]`), []byte(host+"/private"))
		provider, err := q.AddProvider(ctx, database.AddProviderParams{Endpoint: host, Bucket: "private", Credentials: encrypted})
		require.NoError(t, err)
		require.NoError(t, q.DeactivateProvider(ctx))
		n, err := q.ActivateProvider(ctx, database.ActivateProviderParams{ID: provider, Version: 1})
		require.NoError(t, err)
		require.EqualValues(t, 1, n)
		active, err := q.CurrentProvider(ctx)
		require.NoError(t, err)
		require.Equal(t, host, active.Endpoint)
		id, err := q.SaveDocument(ctx, database.SaveDocumentParams{WorkID: 1, Name: "survey.pdf", Category: "Project", ProviderID: active.ID, ObjectKey: rand.Text(), EmployeeID: 1, Checksum: secret[:]})
		require.NoError(t, err)
		ids = append(ids, id)
	}
	for i, id := range ids {
		doc, err := q.Document(ctx, id)
		require.NoError(t, err)
		require.EqualValues(t, i+1, doc.Version)
		provider, err := q.Provider(ctx, doc.ProviderID)
		require.NoError(t, err)
		require.Equal(t, i == 1, provider.Active)
		_, err = s.bucket(provider)
		require.NoError(t, err)
		provider.Endpoint = "different.example.invalid"
		_, err = s.bucket(provider)
		require.Error(t, err)
	}
}

func TestFileTypes(t *testing.T) {
	for name, prefix := range map[string]string{
		"a.PDF": "%PDF-1.7", "b.png": "\x89PNG\r\n\x1a\n", "c.jpg": "\xff\xd8\xff", "d.jpeg": "\xff\xd8\xff",
		"e.csv": "a,b", "f.txt": "notes", "g.dwg": "AC1027",
	} {
		require.True(t, validFile(name, []byte(prefix)), name)
		require.False(t, validFile(name, []byte("MZ\x00")), name)
	}
	require.False(t, validFile("a.exe", []byte("%PDF-1.7")))
}

func TestScan(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	s := server{clamAVEnabled: false}
	require.NoError(t, s.scan(t.Context(), strings.NewReader("unscanned")))
	s.clamAVEnabled = true
	require.Error(t, s.scan(t.Context(), strings.NewReader("clean")))
	script := `#!/bin/sh
[ "$1 $2" = "--stream -" ] || exit 2
read -r data
[ "$data" = clean ]
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "clamdscan"), []byte(script), 0o700))
	require.NoError(t, s.scan(t.Context(), strings.NewReader("clean\n")))
	require.Error(t, s.scan(t.Context(), strings.NewReader("rejected\n")))
}

func testUploads(t *testing.T, handler http.Handler, token string) {
	t.Helper()
	for _, tc := range []struct {
		size   int
		status int
	}{
		{0, 400},
		{1, 415},
		{fileLimit, 503}, // Passes validation and reaches the unconfigured storage check.
		{fileLimit + 1, 413},
		{fileLimit + (2 << 20), 413},
	} {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		require.NoError(t, form.WriteField("work", "1"))
		require.NoError(t, form.WriteField("category", "Project"))
		require.NoError(t, form.WriteField("key", "upload"))
		part, err := form.CreateFormFile("file", "map.pdf")
		require.NoError(t, err)
		_, err = part.Write([]byte("%PDF-1.7")[:min(tc.size, 8)])
		require.NoError(t, err)
		offset := body.Len()
		require.NoError(t, form.Close())
		data := bytes.NewReader(make([]byte, max(0, tc.size-8)))
		req := httptest.NewRequest("POST", "/api/v1/documents/upload", io.MultiReader(bytes.NewReader(body.Bytes()[:offset]), data, bytes.NewReader(body.Bytes()[offset:])))
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if req.MultipartForm != nil {
			require.NoError(t, req.MultipartForm.RemoveAll())
		}
		require.Equal(t, tc.status, w.Code, w.Body.String())
		if tc.size > fileLimit+(1<<20) {
			require.Positive(t, data.Len())
		}
	}
}
