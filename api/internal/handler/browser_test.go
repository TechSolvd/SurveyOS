package handler

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

// Seed a session directly in the disposable database. The production router
// has no test login and Playwright talks to the same handlers as employees.
func TestBrowser(t *testing.T) {
	if os.Getenv("BROWSER_TEST") != "1" {
		t.Skip("set BROWSER_TEST=1 after building web")
	}
	f := setup(t)
	s := Server{db: f.db, key: randBytes(32)}
	ts := httptest.NewUnstartedServer(nil)
	s.origin = "https://" + ts.Listener.Addr().String()
	ts.Config.Handler = s.Routes("../../../web/dist")
	ts.StartTLS()
	defer ts.Close()
	cmd := exec.CommandContext(t.Context(), "pnpm", "e2e")
	cmd.Dir = "../../../web"
	cmd.Env = append(os.Environ(), "TEST_ORIGIN="+s.origin, "STAFF_SESSION="+f.staff, "ADMIN_SESSION="+f.admin, "MANAGER_SESSION="+f.manager)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	require.NoError(t, cmd.Run())
}
