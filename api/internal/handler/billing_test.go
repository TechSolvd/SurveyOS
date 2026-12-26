package handler

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBillingLifecycle(t *testing.T) {
	f := setup(t)
	path := f.job()
	task := f.create(path+"tasks", taskForm{Employee: f.staffID, Description: "Visit"})
	f.create(path+"stage", transitionForm{1, "Hold"})
	f.call(f.staff, path+"tasks", taskForm{Employee: f.staffID, Description: "New"}, 422)
	f.call(f.staff, path+"stage", transitionForm{2, "Cancelled"}, 422)
	f.create(path+"tasks", taskForm{ID: task, Status: "Cancelled"})
	f.create(path+"stage", transitionForm{2, "Resume"})
	f.create(path+"stage", transitionForm{3, "Completed"})
	f.call(f.staff, "billing", nil, 403)
	f.call(f.staff, "performance", nil, 403)
	form := invoiceForm{Amount: "30.10", Number: token(), Due: "2026-02-01"}
	f.call(f.staff, path+"invoices", form, 403)
	require.NoError(t, json.Unmarshal([]byte(f.call(f.manager, path+"invoices", form, 200)), &form.ID))
	f.call(f.staff, path+"stage", transitionForm{4, "Archive"}, 422)
	date := "2026-01-01"
	form.Issued = &date
	form.Revision = 1
	f.call(f.manager, path+"invoices", form, 200)
	pay := paymentForm{Invoice: form.ID, Amount: "10.05", Paid: date}
	key := uuid()
	first := f.send(f.manager, path+"payments", pay, 200, key)
	require.Equal(t, first, f.send(f.manager, path+"payments", pay, 200, key))
	require.Contains(t, f.call(f.manager, "billing", nil, 200), "20.05")
	f.call(f.staff, path+"stage", transitionForm{4, "Archive"}, 422)
	var id int
	require.NoError(t, json.Unmarshal([]byte(first), &id))
	f.call(f.manager, path+"reversals", reversalForm{id, "Returned"}, 200)
	pay.Amount = "30.10"
	f.call(f.manager, path+"payments", pay, 200)
	f.call(f.manager, path+"payments", pay, 409)
	f.create(path+"stage", transitionForm{4, "Archive"})
	f.create(path+"stage", transitionForm{5, "Restore"})
	require.Contains(t, f.call(f.manager, "performance", nil, 200), "30.10")
}
