package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResearch(t *testing.T) {
	f := setup(t)
	path := f.job()
	parent := f.create(path+"parcels", parcelForm{Kind: "Parent", Identifier: "Parent"})
	parcel := f.create(path+"parcels", parcelForm{Kind: "Subject", Parent: &parent, Identifier: "A"})
	plat := f.create(path+"sources", sourceForm{Kind: "Plat", Name: "Map"})
	deed := f.create(path+"sources", sourceForm{Kind: "Deed", Name: "Transfer"})
	record := findingForm{Kind: "Transfer", Parcel: parcel, Grantor: "A", Grantee: "B", Deed: &plat, Sources: []int{plat}}
	f.call(f.staff, path+"findings", record, 422)
	record.Deed = &deed
	f.create(path+"findings", record)
	record.Parcel = parent
	f.create(path+"findings", record)
	f.call(f.staff, f.job()+"findings", record, 422)
	area := "10.5"
	surface := productionForm{Kind: "Impervious surface", Units: "sq ft", Area: &area, Source: &plat}
	id := f.create(path+"production", surface)
	surface.Corrects = &id
	area = "0"
	f.create(path+"production", surface)
	require.Contains(t, f.call(f.staff, path+"research", nil, 200), `"total":"0"`)
}
