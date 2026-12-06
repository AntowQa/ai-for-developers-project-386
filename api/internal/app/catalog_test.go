package app_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntowQa/ai-for-developers-project-386/api/internal/app"
	"github.com/AntowQa/ai-for-developers-project-386/api/internal/booking"
)

// Each real HTTP server owns an isolated PostgreSQL schema, including its fixtures.
func testServer(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	return testServerAt(t, time.Now)
}

func testServerAt(t *testing.T, now func() time.Time) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "booking_test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	isolated := config.Copy()
	isolated.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, isolated)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := booking.Init(ctx, pool); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.NewHandler(pool, now))
	t.Cleanup(server.Close)
	return server, pool
}

func getJSON(t *testing.T, url string, target any) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("GET %s returned %s, %q", url, resp.Status, resp.Header.Get("Content-Type"))
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyCatalog(t *testing.T) {
	server, _ := testServer(t)
	var catalog map[string]any
	getJSON(t, server.URL+"/api/event-types", &catalog)
	want := map[string]any{
		"owner":      map[string]any{"displayName": "Анна", "timeZone": "Europe/Moscow"},
		"eventTypes": []any{},
	}
	if !reflect.DeepEqual(catalog, want) {
		t.Fatalf("catalog = %#v, want %#v", catalog, want)
	}
}

func seedConsultation(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `INSERT INTO event_types (title, duration_minutes)
		VALUES ('Консультация', 30) RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCatalogListsEventTypes(t *testing.T) {
	server, pool := testServer(t)
	id := seedConsultation(t, pool)
	var body struct{ EventTypes []map[string]any }
	getJSON(t, server.URL+"/api/event-types", &body)
	want := []map[string]any{{"id": id, "title": "Консультация", "durationMinutes": float64(30)}}
	if !reflect.DeepEqual(body.EventTypes, want) {
		t.Fatalf("eventTypes = %#v, want %#v", body.EventTypes, want)
	}
}
