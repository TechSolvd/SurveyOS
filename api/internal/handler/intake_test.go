package handler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func (f *fixture) create(path string, form any) int {
	f.Helper()
	var id int
	require.NoError(f.T, json.Unmarshal([]byte(f.call(f.staff, path, form, 200)), &id))
	return id
}

func (f *fixture) newSite() int {
	client := f.create("clients", clientForm{Office: f.office, Kind: "Company", Name: "Example"})
	f.create("contacts", contactForm{Client: client, Name: "Ordering contact", Primary: true})
	return f.create("sites", siteForm{Client: client, Parcel: "A1", Name: "Lot A", Service: "Boundary"})
}

func (f *fixture) job() string {
	return "projects/" + strconv.Itoa(f.create("intake", intakeForm{Site: f.newSite(), Kind: "Direct"})) + "/"
}

func TestProposal(t *testing.T) {
	f := setup(t)
	site := f.newSite()
	lead := f.create("intake", intakeForm{Site: site, Kind: "Inquiry"})
	work := intakeForm{Site: site, Kind: "Proposal"}
	f.call(f.staff, "intake", work, 422)
	f.create("followups", followupForm{ID: lead, Revision: 1, Status: "Qualified"})
	key := uuid()
	id := strings.TrimSpace(f.send(f.staff, "intake", work, 200, key))
	require.Equal(t, id, strings.TrimSpace(f.send(f.staff, "intake", work, 200, key)))
	path := "projects/" + id + "/"
	var proposals []struct {
		ID     int
		Number string
	}
	require.NoError(t, json.Unmarshal([]byte(f.call(f.staff, path+"proposals", nil, 200)), &proposals))
	require.Len(t, proposals, 1)
	p := proposals[0]
	f.create(path+"terms", termsForm{ID: p.ID, Revision: 1, Fee: "120.01", Scope: "Boundary"})
	f.create(path+"decision", decisionForm{ID: p.ID, Revision: 2, Status: "Accepted", Maker: "Client", Decided: "2026-01-01", Evidence: "Letter"})
	var number, stage string
	require.NoError(t, f.db.QueryRow(t.Context(), "select number,stage from projects where id=$1", id).Scan(&number, &stage))
	require.Equal(t, "P-"+number, p.Number)
	require.Equal(t, "Research", stage)
	f.create(path+"terms", termsForm{Fee: "70.50"})
	require.Contains(t, f.call(f.staff, path+"proposals", nil, 200), "70.50")
	require.Contains(t, f.call(f.staff, "projects", nil, 200), number)
	require.Contains(t, f.call(f.staff, "sites", nil, 200), "Converted")
	require.Contains(t, f.call(f.staff, path+"history", nil, 200), "Accepted")
}

func TestConcurrentCreation(t *testing.T) {
	f := setup(t)
	site := f.newSite()
	ids := make(chan int, 2)
	for range 2 {
		go func() {
			result := 0
			defer func() { ids <- result }()
			result = f.create("intake", intakeForm{Site: site, Kind: "Direct"})
		}()
	}
	a, b := <-ids, <-ids
	require.NotEqual(t, a, b)
	var count int
	require.NoError(t, f.db.QueryRow(t.Context(), "select count(distinct number) from projects where id in ($1,$2) and stage='Research'", a, b).Scan(&count))
	require.Equal(t, 2, count)
}

func TestRollover(t *testing.T) {
	f := setup(t)
	tx, err := f.db.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(t.Context()) }()
	for i, year := range []int{2098, 2098, 2099} {
		var number string
		require.NoError(t, tx.QueryRow(t.Context(), "select next_number(make_date($1,1,1))", year).Scan(&number))
		require.Equal(t, fmt.Sprintf("%02d%04d", year%100, i%2+1), number)
	}
}
