package server

import (
	"testing"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func testProjects(t *testing.T, call func(string, string, string) int, pool *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	q := database.New(pool)
	require.Equal(t, 204, call("POST", "offices", `{"name":"East","zone":"America/New_York"}`))
	require.Equal(t, 204, call("POST", "clients", `{"name":"Ordering company","company":true,"office":1,"key":"client"}`))
	const proposed = `{"key":"first","proposed":true,"site":{"name":"Oak","service":"Boundary","office":1,"client":1,"parcel":"123"}}`
	require.Equal(t, 204, call("POST", "projects", proposed))
	require.Equal(t, 409, call("POST", "projects", proposed))
	require.Equal(t, 204, call("POST", "projects", `{"key":"second","site":{"name":"Elm","service":"Topo","office":1,"client":1,"address":"100 Example Drive"}}`))
	require.Equal(t, 200, call("GET", "work", ""))
	require.Equal(t, 204, call("POST", "proposals", `{"work":1,"id":1,"version":1,"status":"Accepted","decisionDate":"2026-06-30","decisionBy":"Jane","evidence":"Signed copy","fee":10250}`))
	require.Equal(t, 409, call("POST", "proposals", `{"work":1,"id":1,"version":1,"status":"Draft"}`))
	jobs, err := q.Projects(ctx, database.ProjectsParams{Privileged: true, Projects: true})
	require.NoError(t, err)
	require.Len(t, jobs, 2)
	require.Equal(t, time.Now().Format("06")+"0001", jobs[1].Work.Number)
	require.Equal(t, time.Now().Format("06")+"0002", jobs[0].Work.Number)
	require.Equal(t, "Research", jobs[0].Work.Stage)
	require.Equal(t, "Research", jobs[1].Work.Stage)
	require.Equal(t, 204, call("POST", "stage", `{"id":2,"version":1,"stage":"Hold"}`))
	require.Equal(t, 409, call("POST", "stage", `{"id":2,"version":2,"stage":"Drafting"}`))
	require.Equal(t, 204, call("POST", "stage", `{"id":2,"version":2,"stage":"Cancelled"}`))
	require.Equal(t, 204, call("POST", "stage", `{"id":2,"version":3,"stage":"Archived"}`))
	require.Equal(t, 204, call("POST", "stage", `{"id":2,"version":4,"stage":"Cancelled"}`))
	testBilling(t, call)
	testActivity(t, call)
	testResearch(t, call)
	require.Equal(t, 204, call("POST", "changes", `{"work":1,"key":"first"}`))
	require.Equal(t, 200, call("POST", "proposals/read", `{"id":1}`))
	require.Equal(t, 204, call("POST", "proposals", `{"work":1,"id":2,"version":1,"status":"Accepted","decisionBy":"Sam","decisionDate":"2026-01-01","evidence":"Email"}`))
	require.Equal(t, 204, call("POST", "leads/new", `{"office":1,"prospect":"New","key":"new"}`))
	require.Equal(t, 204, call("POST", "leads/follow", `{"lead":1,"version":1,"status":"Qualified"}`))
	require.Equal(t, 204, call("POST", "projects", `{"lead":1,"leadVersion":2,"key":"intake","site":{"name":"New","service":"Topo","office":1,"client":1,"parcel":"New"}}`))
	require.Equal(t, 200, call("GET", "leads", ""))
	require.Equal(t, 204, call("POST", "contacts", `{"client":1,"name":"Ordering contact","primary":true}`))
	require.Equal(t, 204, call("POST", "contacts/assign", `{"work":1,"contact":1}`))
	require.Equal(t, 200, call("POST", "clients/account", `{"client":1}`))
	require.Equal(t, 200, call("GET", "configuration", ""))
	require.Equal(t, 403, call("POST", "documents/read", `{"id":1}`))
	require.Equal(t, 204, call("POST", "plat", `{"work":1,"kind":"Impervious surface","label":"Drive","area":"25.50","key":"drive"}`))
	require.Equal(t, 204, call("POST", "control", `{"work":1,"label":"Point","key":"point"}`))
	require.Equal(t, 204, call("POST", "control", `{"work":1,"id":1,"version":1,"label":"Corrected","key":"correction"}`))
	require.Equal(t, 204, call("POST", "lots", `{"work":1,"number":"1","key":"lot"}`))
	require.Equal(t, 204, call("POST", "deliverables", `{"work":1,"lot":1,"name":"Plat","ordered":"2026-12-20","key":"lot-delivery"}`))
	require.Equal(t, 200, call("POST", "production", `{"id":1}`))
	require.Equal(t, 204, call("POST", "progress", `{"work":1,"estimatedMinutes":"45","estimatedPoints":"100","collectedPoints":"0"}`))
	require.Equal(t, 200, call("GET", "dashboard", ""))
	require.Equal(t, 200, call("GET", "performance", ""))
	numbers := make(chan string, 25)
	for range 25 {
		go func() {
			number, err := nextNumber(ctx, q, 2098)
			if err != nil {
				t.Error(err)
			}
			numbers <- number
		}()
	}
	seen := map[string]bool{}
	for range 25 {
		seen[<-numbers] = true
	}
	require.Len(t, seen, 25)
	next, err := nextNumber(ctx, q, 2099)
	require.NoError(t, err)
	require.Equal(t, "990001", next)
}
