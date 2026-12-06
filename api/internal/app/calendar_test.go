package app_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

type availability struct {
	FromDate    string
	ThroughDate string
	TimeZone    string
	Slots       []struct{ StartsAt, EndsAt string }
}

func TestCalendarWindowAndWorkday(t *testing.T) {
	now := time.Date(2026, 12, 7, 7, 0, 0, 0, time.UTC) // Monday at 10:00 in Moscow.
	server, pool := testServerAt(t, func() time.Time { return now })
	id := seedConsultation(t, pool)
	if _, err := pool.Exec(t.Context(), "UPDATE event_types SET duration_minutes=25 WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}

	var got availability
	getJSON(t, server.URL+"/api/event-types/"+id+"/slots", &got)
	if got.FromDate != "2026-12-07" || got.ThroughDate != "2026-12-20" || got.TimeZone != "Europe/Moscow" {
		t.Fatalf("wrong calendar window: %s to %s in %s", got.FromDate, got.ThroughDate, got.TimeZone)
	}
	if len(got.Slots) != 177 {
		t.Fatalf("got %d slots, want 15 today and 18 on each of 9 further weekdays", len(got.Slots))
	}
	for _, check := range []struct {
		index      int
		start, end string
	}{
		{0, "2026-12-07T07:30:00Z", "2026-12-07T07:55:00Z"},
		{14, "2026-12-07T14:30:00Z", "2026-12-07T14:55:00Z"},
		{15, "2026-12-08T06:00:00Z", "2026-12-08T06:25:00Z"},
		{87, "2026-12-14T06:00:00Z", "2026-12-14T06:25:00Z"},
		{176, "2026-12-18T14:30:00Z", "2026-12-18T14:55:00Z"},
	} {
		if slot := got.Slots[check.index]; slot.StartsAt != check.start || slot.EndsAt != check.end {
			t.Errorf("slot %d = %+v, want %s to %s", check.index, slot, check.start, check.end)
		}
	}
}

func TestCalendarExcludesOverlapsAcrossTypesAndAllowsAdjacentCalls(t *testing.T) {
	server, pool := testServerAt(t, func() time.Time { return time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC) })
	id := seedConsultation(t, pool)
	_, err := pool.Exec(t.Context(), `WITH other AS (
		INSERT INTO event_types (title, duration_minutes) VALUES ('Знакомство', 60) RETURNING id
	) INSERT INTO bookings(event_type_id, starts_at, ends_at, guest_name, guest_email)
	SELECT id, '2026-12-07 07:00Z', '2026-12-07 08:00Z', 'Иван', 'a@example.org' FROM other`)
	if err != nil {
		t.Fatal(err)
	}
	var got availability
	getJSON(t, server.URL+"/api/event-types/"+id+"/slots", &got)
	if len(got.Slots) < 3 || got.Slots[1].EndsAt != "2026-12-07T07:00:00Z" || got.Slots[2].StartsAt != "2026-12-07T08:00:00Z" {
		t.Fatalf("want adjacent slots ending at 10:00 and starting at 11:00 MSK, got %v", got.Slots)
	}
}

func TestCalendarUnknownEventType(t *testing.T) {
	server, _ := testServer(t)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/api/event-types/unknown/slots", nil)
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
	var body struct{ Code, Message string }
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("got %s, want 404", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "event_type_not_found" || body.Message != "Тип встречи не найден" {
		t.Fatalf("unexpected error: %+v", body)
	}
}

func TestCalendarMovesAtMoscowMidnight(t *testing.T) {
	for _, tc := range []struct {
		label                  string
		now                    string
		first, last, lastStart string
	}{
		{"before midnight", "2026-12-07T20:59:59Z", "2026-12-07", "2026-12-20", "2026-12-18T14:00:00Z"},
		{"at midnight", "2026-12-07T21:00:00Z", "2026-12-08", "2026-12-21", "2026-12-21T14:00:00Z"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			server, pool := testServerAt(t, func() time.Time { return now })
			id := seedConsultation(t, pool)
			if _, err := pool.Exec(t.Context(), "UPDATE event_types SET duration_minutes=60 WHERE id=$1", id); err != nil {
				t.Fatal(err)
			}
			var got availability
			getJSON(t, server.URL+"/api/event-types/"+id+"/slots", &got)
			if got.FromDate != tc.first || got.ThroughDate != tc.last || len(got.Slots) == 0 || got.Slots[len(got.Slots)-1].StartsAt != tc.lastStart {
				t.Fatalf("want %s to %s, final hour-long call starting at %s, got %+v", tc.first, tc.last, tc.lastStart, got)
			}
		})
	}
}

func TestCalendarKeepsWindowWhenFullyOccupied(t *testing.T) {
	server, pool := testServerAt(t, func() time.Time { return time.Date(2026, 12, 7, 7, 10, 0, 0, time.UTC) })
	id := seedConsultation(t, pool)
	_, err := pool.Exec(t.Context(), `INSERT INTO bookings(event_type_id, starts_at, ends_at, guest_name, guest_email)
	SELECT $1, day + interval '6 hours', day + interval '15 hours', 'Иван', 'a@example.org'
	FROM generate_series('2026-12-07 00:00Z'::timestamptz, '2026-12-18 00:00Z', interval '1 day') day
	WHERE extract(isodow FROM day AT TIME ZONE 'UTC') <= 5`, id)
	if err != nil {
		t.Fatal(err)
	}
	var got availability
	getJSON(t, server.URL+"/api/event-types/"+id+"/slots", &got)
	if got.FromDate != "2026-12-07" || got.ThroughDate != "2026-12-20" || got.Slots == nil || len(got.Slots) != 0 {
		t.Fatalf("unexpected empty calendar: %+v", got)
	}
}
