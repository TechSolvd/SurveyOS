package handler

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Exercise each list through the router so SQL parameter types, office
// filters and JSON encoding are checked against the migrated database.
func TestEmployeeLists(t *testing.T) {
	f := setup(t)
	path := f.job()
	for _, route := range []string{"clients", "contacts", "sites", "projects", "directory", "tasks", "assignments", "schedule", "time", "offices", path + "research", path + "proposals", path + "documents", path + "history"} {
		t.Run(route, func(t *testing.T) {
			var rows []json.RawMessage
			require.NoError(t, json.Unmarshal([]byte(f.call(f.staff, route, nil, 200)), &rows))
			require.NotNil(t, rows)
		})
	}
	for _, route := range []string{"employees", "roles", "hr", "hr/staff", "company", "billing", "performance", "identity", "storage", "permissions"} {
		f.call(f.staff, route, nil, 403)
		f.call(f.admin, route, nil, 200)
	}
}
