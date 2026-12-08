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
	errorBody := postJSON(t, server.URL+"/api/event-types", `{"id":"intro","title":"Встреча","durationMinutes":30}`, 500)
	if errorBody["code"] != "internal_error" || errorBody["message"] == "" {
		t.Fatalf("unexpected error body: %#v", errorBody)
	}
}

func TestEventTypeDurationBounds(t *testing.T) {
	server, _ := testServer(t)
	for id, minutes := range map[string]int{"x": 1, "X": 540} {
		body := fmt.Sprintf(`{"id":%q,"title":"Встреча","description":"Детали","durationMinutes":%d}`, id, minutes)
		created := postJSON(t, server.URL+"/api/event-types", body, 201)
		if created["durationMinutes"] != float64(minutes) || created["description"] != "Детали" || created["id"] != id {
			t.Fatalf("created = %#v", created)
		}
	}
}

func TestInvalidEventType(t *testing.T) {
	server, _ := testServer(t)
	cases := []struct{ name, body, field string }{
		{"missing id", `{"title":"Event","durationMinutes":20}`, "id"},
		{"null id", `{"id":null,"title":"Event","durationMinutes":20}`, "id"},
		{"numeric id", `{"id":5,"title":"Event","durationMinutes":20}`, "id"},
		{"empty id", `{"id":"","title":"Event","durationMinutes":20}`, "id"},
		{"leading space", `{"id":" intro","title":"Event","durationMinutes":20}`, "id"},
		{"trailing newline", `{"id":"intro\n","title":"Event","durationMinutes":20}`, "id"},
		{"slash", `{"id":"a/b","title":"Event","durationMinutes":20}`, "id"},
		{"non-ASCII id", `{"id":"встреча","title":"Event","durationMinutes":20}`, "id"},
		{"long id", fmt.Sprintf(`{"id":%q,"title":"Event","durationMinutes":20}`, strings.Repeat("a", 65)), "id"},
		{"missing title", `{"id":"intro","durationMinutes":20}`, "title"},
		{"blank title", `{"id":"intro","title":"  \t","durationMinutes":20}`, "title"},
		{"wrong title type", `{"id":"intro","title":23,"durationMinutes":20}`, "title"},
		{"missing duration", `{"id":"intro","title":"Event"}`, "durationMinutes"},
		{"zero duration", `{"id":"intro","title":"Event","durationMinutes":0}`, "durationMinutes"},
		{"too long", `{"id":"intro","title":"Event","durationMinutes":541}`, "durationMinutes"},
		{"fractional duration", `{"id":"intro","title":"Event","durationMinutes":1.5}`, "durationMinutes"},
		{"string duration", `{"id":"intro","title":"Event","durationMinutes":"25"}`, "durationMinutes"},
		{"wrong description type", `{"id":"intro","title":"Event","durationMinutes":20,"description":5}`, "description"},
		{"null description", `{"id":"intro","title":"Event","durationMinutes":20,"description":null}`, "description"},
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
	id := strings.Repeat("Ab0_", 15) + "-xyz"
	created := postJSON(t, url, fmt.Sprintf(`{"id":%q,"title":"Разбор","durationMinutes":25}`, id), 201)
	want := map[string]any{"title": "Разбор", "durationMinutes": float64(25), "id": id}
	if !reflect.DeepEqual(created, want) {
		t.Fatalf("created = %#v, want %#v", created, want)
	}
	duplicate := postJSON(t, url, fmt.Sprintf(`{"id":%q,"title":"Другая встреча","durationMinutes":45}`, id), 409)
	if duplicate["code"] != "event_type_id_conflict" || duplicate["field"] != "id" || duplicate["message"] != "Этот ID типа встречи уже занят" {
		t.Fatalf("duplicate error = %#v", duplicate)
	}
	var catalog struct{ EventTypes []map[string]any }
	getJSON(t, url, &catalog)
	if !reflect.DeepEqual(catalog.EventTypes, []map[string]any{want}) {
		t.Fatalf("catalog = %#v", catalog)
	}
}
