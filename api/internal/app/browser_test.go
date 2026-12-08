//go:build browser

package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

func TestBookingInBrowser(t *testing.T) {
	var instant atomic.Int64
	instant.Store(time.Date(2026, 12, 7, 7, 10, 0, 0, time.UTC).UnixMilli())
	server, pool := testServerAt(t, func() time.Time { return time.UnixMilli(instant.Load()) })
	clock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		at, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("at"))
		if r.Method != http.MethodPut || err != nil {
			http.Error(w, "expected PUT with RFC3339 timestamp", http.StatusBadRequest)
			return
		}
		instant.Store(at.UnixMilli())
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(clock.Close)
	seedConsultation(t, pool)
	cmd := exec.CommandContext(t.Context(), "node", "e2e/run.mjs")
	cmd.Dir = "../../../web"
	cmd.Env = append(os.Environ(), "BOOKING_API_URL="+server.URL, "BOOKING_CLOCK_URL="+clock.URL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
