//go:build browser

package app_test

import (
	"os"
	"os/exec"
	"testing"
)

func TestBookingInBrowser(t *testing.T) {
	server, pool := testServer(t)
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
