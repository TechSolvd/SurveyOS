package handler

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDocuments(t *testing.T) {
	f := setup(t)
	path := f.job()
	project, _ := strconv.Atoi(strings.Split(path, "/")[1])
	f.call(f.manager, "storage", nil, 403)
	f.call(f.staff, path+"documents?category=Billing", map[string]string{}, 403)
	require.False(t, validFile("map.pdf", []byte("wrong format")))
	require.True(t, validFile("map.pdf", []byte("%PDF-1.7")))
	var old, current int
	for _, id := range []*int{&old, &current} {
		require.NoError(t, f.db.QueryRow(t.Context(), "insert into storage(endpoint,bucket,region,credentials) values('example.invalid',$1,'',decode(repeat('00',32),'hex')) returning id", token()).Scan(id))
	}
	var file int
	require.NoError(t, f.db.QueryRow(t.Context(), `insert into documents(project,category,name,version,storage,object_key,checksum,actor)
 values($1,'Billing','bill.pdf',1,$2,$3,$4,$5) returning id`, project, old, token(), digest("file"), f.staffID).Scan(&file))
	require.JSONEq(t, "[]", f.call(f.staff, path+"documents", nil, 200))
	require.Contains(t, f.call(f.manager, path+"documents", nil, 200), "bill.pdf")
	f.call(f.manager, path+"documents/"+strconv.Itoa(file), nil, 403)
	tx, err := f.db.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(t.Context()) }()
	_, err = tx.Exec(t.Context(), "update storage set active=(id=$1)", current)
	require.NoError(t, err)
	var provider int
	require.NoError(t, tx.QueryRow(t.Context(), "select storage from documents where id=$1", file).Scan(&provider))
	require.Equal(t, old, provider)
}
