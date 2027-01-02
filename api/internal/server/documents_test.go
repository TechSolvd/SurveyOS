package server

import (
	"crypto/rand"
	"crypto/sha256"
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
