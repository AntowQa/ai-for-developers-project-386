package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func bookingBody(id, startsAt string) string {
	return fmt.Sprintf(`{"eventTypeId":%q,"startsAt":%q,"guestName":"  Иван ","guestEmail":" ivan@example.org ","comment":" Обсудим макет "}`, id, startsAt)
}

func mondayMorning() time.Time {
	return time.Date(2026, 12, 7, 6, 0, 0, 0, time.UTC)
}

func TestCreateBookingConfirmsSlot(t *testing.T) {
	server, pool := testServerAt(t, mondayMorning)
	eventID := seedConsultation(t, pool)
	got := postJSON(t, server.URL+"/api/bookings", bookingBody(eventID, "2026-12-07T10:00:00+03:00"), 201)
	id, ok := got["id"].(string)
	if !ok || id == "" {
		t.Fatalf("missing booking ID: %#v", got)
	}
	want := map[string]any{"id": id, "eventTypeId": eventID, "eventTypeTitle": "Консультация", "startsAt": "2026-12-07T07:00:00Z", "endsAt": "2026-12-07T07:30:00Z", "timeZone": "Europe/Moscow"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("confirmation = %#v, want %#v", got, want)
	}
	var upcoming []map[string]string
	getJSON(t, server.URL+"/api/bookings/upcoming", &upcoming)
	if len(upcoming) != 1 || upcoming[0]["id"] != id || upcoming[0]["guestName"] != "Иван" ||
		upcoming[0]["guestEmail"] != "ivan@example.org" || upcoming[0]["comment"] != "Обсудим макет" {
		t.Fatalf("unexpected owner view: %#v", upcoming)
	}
}

func TestCreateBookingValidation(t *testing.T) {
	server, pool := testServerAt(t, mondayMorning)
	eventID := seedConsultation(t, pool)
	url := server.URL + "/api/bookings"
	if got := postJSON(t, url, `{"eventTypeId":`, 400); got["code"] != "invalid_json" || got["message"] != "Не удалось прочитать JSON" {
		t.Fatalf("malformed JSON = %#v", got)
	}
	for _, tc := range []struct {
		label, field string
		value        any // nil represents an omitted field.
		status       int
		code         string
	}{
		{"missing type", "eventTypeId", nil, 422, "invalid_field"},
		{"empty type", "eventTypeId", " ", 422, "invalid_field"},
		{"incorrect type ID", "eventTypeId", 42, 422, "invalid_field"},
		{"unknown type", "eventTypeId", "unknown", 404, "event_type_not_found"},
		{"missing start", "startsAt", nil, 422, "invalid_field"},
		{"start is not a string", "startsAt", false, 422, "invalid_field"},
		{"start without offset", "startsAt", "2026-12-07T10:00:00", 422, "invalid_field"},
		{"invalid UTC offset", "startsAt", "2026-12-07T10:00:00+24:00", 422, "invalid_field"},
		{"already started", "startsAt", "2026-12-07T06:00:00Z", 422, "invalid_slot"},
		{"past", "startsAt", "2026-12-04T06:00:00Z", 422, "invalid_slot"},
		{"outside window", "startsAt", "2026-12-21T06:00:00Z", 422, "invalid_slot"},
		{"weekend", "startsAt", "2026-12-12T06:00:00Z", 422, "invalid_slot"},
		{"off grid", "startsAt", "2026-12-07T07:15:00Z", 422, "invalid_slot"},
		{"fractional second", "startsAt", "2026-12-07T07:00:00.01Z", 422, "invalid_slot"},
		{"subnanosecond offset from grid", "startsAt", "2026-12-07T07:00:00.0000000001Z", 422, "invalid_slot"},
		{"outside working hours", "startsAt", "2026-12-08T05:30:00Z", 422, "invalid_slot"},
		{"beyond closing", "startsAt", "2026-12-07T15:00:00Z", 422, "invalid_slot"},
		{"missing name", "guestName", nil, 422, "invalid_field"},
		{"blank name", "guestName", " \t", 422, "invalid_field"},
		{"incorrect name type", "guestName", 12, 422, "invalid_field"},
		{"missing email", "guestEmail", nil, 422, "invalid_field"},
		{"blank email", "guestEmail", " \t", 422, "invalid_field"},
		{"incorrect email type", "guestEmail", false, 422, "invalid_field"},
		{"malformed email", "guestEmail", "no-at-sign", 422, "invalid_field"},
		{"address with display name", "guestEmail", "Ivan <ivan@example.org>", 422, "invalid_field"},
		{"incorrect comment type", "comment", 123, 422, "invalid_field"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			var fields map[string]any
			if err := json.Unmarshal([]byte(bookingBody(eventID, "2026-12-07T07:00:00Z")), &fields); err != nil {
				t.Fatal(err)
			}
			if tc.value == nil {
				delete(fields, tc.field)
			} else {
				fields[tc.field] = tc.value
			}
			b, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			got := postJSON(t, url, string(b), tc.status)
			if got["code"] != tc.code || got["message"] == "" || (tc.status == 422 && got["field"] != tc.field) {
				t.Fatalf("error = %#v", got)
			}
		})
	}
}

func TestBookingRejectsPartialOverlapAndAllowsAdjacentStart(t *testing.T) {
	server, pool := testServerAt(t, mondayMorning)
	shortID := seedConsultation(t, pool)
	hour := postJSON(t, server.URL+"/api/event-types", `{"id":"review-session","title":"Разбор","durationMinutes":60}`, 201)
	url := server.URL + "/api/bookings"
	postJSON(t, url, bookingBody(hour["id"].(string), "2026-12-07T10:00:00+03:00"), 201)
	conflict := postJSON(t, url, bookingBody(shortID, "2026-12-07T10:30:00+03:00"), 409)
	if conflict["code"] != "slot_conflict" || conflict["message"] != "Это время уже занято. Выберите другой слот" {
		t.Fatalf("conflict = %#v", conflict)
	}
	postJSON(t, url, bookingBody(shortID, "2026-12-07T11:00:00+03:00"), 201)
}

func TestBookingConcurrentPartialOverlap(t *testing.T) {
	server, pool := testServerAt(t, mondayMorning)
	shortID := seedConsultation(t, pool)
	hour := postJSON(t, server.URL+"/api/event-types", `{"id":"review-session","title":"Разбор","durationMinutes":60}`, 201)
	candidates := []struct{ id, start string }{
		{hour["id"].(string), "2026-12-07T07:00:00Z"},
		{shortID, "2026-12-07T07:30:00Z"},
		{hour["id"].(string), "2026-12-07T07:30:00Z"},
	}
	start := make(chan struct{})
	type outcome struct {
		resp *http.Response
		err  error
	}
	results := make(chan outcome, len(candidates))
	for _, candidate := range candidates {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"/api/bookings", strings.NewReader(bookingBody(candidate.id, candidate.start)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		go func() {
			<-start
			resp, err := server.Client().Do(req)
			results <- outcome{resp, err}
		}()
	}
	close(start)
	statuses := map[int]int{}
	var winnerID string
	for range candidates {
		got := <-results
		if got.err != nil {
			t.Fatal(got.err)
		}
		var body struct{ ID, Code string }
		err := json.NewDecoder(got.resp.Body).Decode(&body)
		if closeErr := got.resp.Body.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		if err != nil {
			t.Fatal(err)
		}
		statuses[got.resp.StatusCode]++
		if got.resp.StatusCode == 201 {
			winnerID = body.ID
		}
		if got.resp.StatusCode == 409 && body.Code != "slot_conflict" {
			t.Fatalf("conflict code = %q", body.Code)
		}
	}
	if statuses[201] != 1 || statuses[409] != len(candidates)-1 {
		t.Fatalf("overlapping requests returned %v, want one 201 and %d conflicts", statuses, len(candidates)-1)
	}
	var upcoming []struct{ ID string }
	getJSON(t, server.URL+"/api/bookings/upcoming", &upcoming)
	if len(upcoming) != 1 || winnerID == "" || upcoming[0].ID != winnerID {
		t.Fatalf("owner sees %+v, want only winning booking %q", upcoming, winnerID)
	}
	for _, candidate := range candidates {
		var calendar availability
		getJSON(t, server.URL+"/api/event-types/"+candidate.id+"/slots", &calendar)
		if len(calendar.Slots) == 0 {
			t.Fatal("expected other available slots")
		}
		for _, slot := range calendar.Slots {
			if slot.StartsAt == candidate.start {
				t.Errorf("occupied slot %s still available for %s", candidate.start, candidate.id)
			}
		}
	}
}

func TestBookingOptionalComment(t *testing.T) {
	server, pool := testServerAt(t, mondayMorning)
	id := seedConsultation(t, pool)
	for _, tc := range []struct{ start, comment string }{
		{"2026-12-07T07:00:00Z", ""},
		{"2026-12-07T07:30:00Z", `,"comment":"   "`},
	} {
		payload := fmt.Sprintf(`{"eventTypeId":%q,"startsAt":%q,"guestName":"Иван","guestEmail":"i@example.org"%s}`, id, tc.start, tc.comment)
		postJSON(t, server.URL+"/api/bookings", payload, 201)
	}
	var upcoming []map[string]string
	getJSON(t, server.URL+"/api/bookings/upcoming", &upcoming)
	if len(upcoming) != 2 {
		t.Fatalf("got %d bookings, want 2", len(upcoming))
	}
	for _, booking := range upcoming {
		if _, present := booking["comment"]; present {
			t.Fatalf("unexpected comment for %s", booking["id"])
		}
	}
}
