package server

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func testActivity(t *testing.T, call func(string, string, string) int) {
	t.Helper()
	require.Equal(t, 204, call("POST", "assignments", `{"work":1,"employee":1,"responsibility":"Researcher"}`))
	require.Equal(t, 204, call("POST", "assignments", `{"work":1,"employee":1,"responsibility":"Checker"}`))
	require.Equal(t, 204, call("POST", "assignments/remove", `{"work":1,"employee":1,"responsibility":"Checker"}`))
	require.Equal(t, 204, call("POST", "tasks", `{"work":1,"employee":1,"description":"Research","due":"2026-12-31","key":"task"}`))
	require.Equal(t, 204, call("POST", "visits", `{"work":1,"activity":"Field","crew":[1],"starts":"2026-12-30T09:00","ends":"2026-12-30T11:00","key":"first"}`))
	require.Equal(t, 409, call("POST", "visits", `{"work":1,"activity":"Field","crew":[1],"starts":"2026-12-30T10:00","ends":"2026-12-30T12:00","key":"conflict"}`))
	require.Equal(t, 204, call("POST", "visits", `{"work":1,"activity":"Field","crew":[1],"starts":"2026-12-30T11:00","ends":"2026-12-30T12:00","key":"next"}`))
	require.Equal(t, 409, call("POST", "stage", `{"id":1,"version":2,"stage":"Completed"}`))
	require.Equal(t, 204, call("POST", "time", `{"work":1,"day":"2026-12-30","activity":"Travel","minutes":60,"key":"time"}`))
	const correction = `{"work":1,"day":"2026-12-30","activity":"Travel","minutes":30,"id":1,"version":1}`
	require.Equal(t, 204, call("POST", "time", correction))
	require.Equal(t, 409, call("POST", "time", correction))
	require.Equal(t, 200, call("POST", "activity", `{"id":1}`))
	require.Equal(t, 200, call("GET", "schedule", ""))
	require.Equal(t, 200, call("POST", "availability", `{"office":1,"starts":"2026-12-30T10:00","ends":"2026-12-30T12:00"}`))
	require.Equal(t, 200, call("GET", "time/mine", ""))
	require.Equal(t, 200, call("POST", "time/history", `{"id":1}`))
}

func TestActiveStage(t *testing.T) {
	for _, stage := range []string{"Proposal", "Hold", "Completed", "Cancelled", "Archived", ""} {
		require.False(t, activeStage(stage), stage)
	}
	for _, stage := range []string{"Research", "Fieldwork", "Drafting", "Review", "Rework", "Delivery"} {
		require.True(t, activeStage(stage), stage)
	}
}
