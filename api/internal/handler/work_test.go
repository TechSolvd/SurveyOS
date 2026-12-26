package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWork(t *testing.T) {
	f := setup(t)
	path := f.job()
	for _, role := range []string{"Researcher", "Checker"} {
		f.create(path+"assignments", assignmentForm{Employee: f.staffID, Responsibility: role})
	}
	f.create(path+"tasks", taskForm{Employee: f.staffID, Description: "Check deed"})
	visit := visitForm{Activity: "Fieldwork", Starts: "2026-12-15T08:00", Ends: "2026-12-15T09:00", Crew: []int{f.staffID}}
	f.create(path+"schedule", visit)
	other := f.job()
	f.call(f.staff, other+"schedule", visit, 409)
	visit.Starts = visit.Ends
	visit.Ends = "2026-12-15T10:00"
	f.create(other+"schedule", visit)
	require.Contains(t, f.call(f.staff, "schedule", nil, 200), "08:00")
	require.JSONEq(t, "[]", f.call(f.staff, "time", nil, 200))
	entry := effortForm{Worked: "2026-12-15", Activity: "Fieldwork", Hours: "1.50"}
	id := f.create(path+"time", entry)
	entry.Replaces = &id
	entry.Hours = "2.25"
	f.create(path+"time", entry)
	f.call(f.staff, path+"time", entry, 409)
	var hours float64
	require.NoError(t, f.db.QueryRow(t.Context(), "select sum(hours) from current_effort where employee=$1", f.staffID).Scan(&hours))
	require.Equal(t, 2.25, hours)
}
