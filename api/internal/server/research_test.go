package server

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func testResearch(t *testing.T, call func(string, string, string) int) {
	t.Helper()
	require.Equal(t, 204, call("POST", "parcels", `{"work":1,"relationship":"Parent","identifier":"P","key":"p"}`))
	require.Equal(t, 204, call("POST", "parcels", `{"work":1,"relationship":"Subject","identifier":"S","parent":1,"key":"s"}`))
	require.Equal(t, 204, call("POST", "sources", `{"work":1,"kind":"Deed","reference":"Recorded deed","key":"d"}`))
	require.Equal(t, 409, call("POST", "findings", `{"work":1,"kind":"Transfer","parcel":2,"grantor":"A","grantee":"B","key":"t"}`))
	require.Equal(t, 204, call("POST", "findings", `{"work":1,"kind":"Transfer","parcel":2,"source":1,"grantor":"A","grantee":"B","key":"t"}`))
	require.Equal(t, 204, call("POST", "findings", `{"work":1,"kind":"Easement","parcel":1,"source":1,"key":"e"}`))
	require.Equal(t, 200, call("POST", "research", `{"id":1}`))
}
