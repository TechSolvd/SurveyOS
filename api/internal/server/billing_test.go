package server

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func testBilling(t *testing.T, call func(string, string, string) int) {
	t.Helper()
	require.Equal(t, 204, call("POST", "invoices", `{"work":2,"amount":10001,"number":"A","due":"2027-01-10","key":"a"}`))
	const archive = `{"id":2,"version":5,"stage":"Archived"}`
	require.Equal(t, 409, call("POST", "stage", archive))
	require.Equal(t, 204, call("POST", "invoices/issue", `{"work":2,"id":1}`))
	const partial = `{"work":2,"invoice":1,"amount":4000,"key":"b"}`
	require.Equal(t, 204, call("POST", "payments", partial))
	require.Equal(t, 409, call("POST", "payments", partial))
	require.Equal(t, 409, call("POST", "stage", archive))
	require.Equal(t, 204, call("POST", "payments/reverse", `{"work":2,"id":1,"reason":"Correction"}`))
	require.Equal(t, 204, call("POST", "payments", `{"work":2,"invoice":1,"amount":10001,"key":"c"}`))
	require.Equal(t, 200, call("POST", "billing", `{"id":2}`))
	require.Equal(t, 204, call("POST", "stage", archive))
}
