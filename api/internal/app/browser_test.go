//go:build browser

package app_test

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestBookingInBrowser(t *testing.T) {
	server, pool := testServerAt(t, func() time.Time { return time.Date(2026, 12, 7, 7, 10, 0, 0, time.UTC) })
	seedConsultation(t, pool)
	cmd := exec.CommandContext(t.Context(), "node", "e2e/run.mjs")
	cmd.Dir = "../../../web"
	cmd.Env = append(os.Environ(), "BOOKING_API_URL="+server.URL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
