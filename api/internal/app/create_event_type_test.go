package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func postJSON(t *testing.T, url, body string, status int) map[string]any {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if resp.StatusCode != status || resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("POST %s = %s (%s), want %d application/json", url, resp.Status, resp.Header.Get("Content-Type"), status)
	}
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestEventTypeRequestBody(t *testing.T) {
	server, _ := testServer(t)
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"malformed", `{"title":`, 400, "invalid_json"},
		{"empty", "", 400, "invalid_json"},
		{"extra JSON value", `{"title":"Встреча","durationMinutes":25} {}`, 400, "invalid_json"},
		{"non-object", `[]`, 422, "invalid_field"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := postJSON(t, server.URL+"/api/event-types", tc.body, tc.status)
			if body["code"] != tc.code {
				t.Fatalf("body = %#v", body)
			}
		})
	}
}

func TestEventTypeDatabaseFailureIsJSON(t *testing.T) {
	server, pool := testServer(t)
	pool.Close()
	errorBody := postJSON(t, server.URL+"/api/event-types", `{"title":"Встреча","durationMinutes":30}`, 500)
	if errorBody["code"] != "internal_error" || errorBody["message"] == "" {
		t.Fatalf("unexpected error body: %#v", errorBody)
	}
}

func TestEventTypeDurationBounds(t *testing.T) {
	server, _ := testServer(t)
	for _, minutes := range []int{1, 540} {
		body := fmt.Sprintf(`{"id":"client-id","title":"Встреча","description":"Детали","durationMinutes":%d}`, minutes)
		created := postJSON(t, server.URL+"/api/event-types", body, 201)
		if created["durationMinutes"] != float64(minutes) || created["description"] != "Детали" || created["id"] == "client-id" {
			t.Fatalf("created = %#v", created)
		}
	}
}

func TestInvalidEventType(t *testing.T) {
	server, _ := testServer(t)
	cases := []struct{ name, body, field string }{
		{"missing title", `{"durationMinutes":20}`, "title"},
		{"blank title", `{"title":"  \t","durationMinutes":20}`, "title"},
		{"wrong title type", `{"title":23,"durationMinutes":20}`, "title"},
		{"missing duration", `{"title":"Event"}`, "durationMinutes"},
		{"zero duration", `{"title":"Event","durationMinutes":0}`, "durationMinutes"},
		{"too long", `{"title":"Event","durationMinutes":541}`, "durationMinutes"},
		{"fractional duration", `{"title":"Event","durationMinutes":1.5}`, "durationMinutes"},
		{"string duration", `{"title":"Event","durationMinutes":"25"}`, "durationMinutes"},
		{"wrong description type", `{"title":"Event","durationMinutes":20,"description":5}`, "description"},
		{"null description", `{"title":"Event","durationMinutes":20,"description":null}`, "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := postJSON(t, server.URL+"/api/event-types", tc.body, 422)
			if result["code"] != "invalid_field" || result["field"] != tc.field || result["message"] == "" {
				t.Fatalf("invalid field error = %#v", result)
			}
		})
	}
}

func TestCreateEventTypeAppearsInCatalog(t *testing.T) {
	server, _ := testServer(t)
	url := server.URL + "/api/event-types"
	created := postJSON(t, url, `{"title":"Разбор","durationMinutes":25}`, 201)
	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatalf("missing server ID: %#v", created)
	}
	want := map[string]any{"title": "Разбор", "durationMinutes": float64(25), "id": id}
	if !reflect.DeepEqual(created, want) {
		t.Fatalf("created = %#v, want %#v", created, want)
	}
	var catalog struct{ EventTypes []map[string]any }
	getJSON(t, url, &catalog)
	if !reflect.DeepEqual(catalog.EventTypes, []map[string]any{want}) {
		t.Fatalf("catalog = %#v", catalog)
	}
}
