package app_test

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestUpcomingBookings(t *testing.T) {
	var clock atomic.Int64
	clock.Store(mondayMorning().Unix())
	server, pool := testServerAt(t, func() time.Time { return time.Unix(clock.Load(), 0) })
	shortID := seedConsultation(t, pool)
	hourID := postJSON(t, server.URL+"/api/event-types", `{"id":"review-session","title":"Разбор","durationMinutes":60}`, 201)["id"].(string)
	bookings := server.URL + "/api/bookings"
	// Create the later appointment first, without a comment.
	later := postJSON(t, bookings, fmt.Sprintf(`{"eventTypeId":%q,"startsAt":"2026-12-07T08:30:00Z","guestName":"Ольга","guestEmail":"olga@example.org"}`, shortID), 201)
	current := postJSON(t, bookings, bookingBody(hourID, "2026-12-07T07:00:00Z"), 201)
	wantCurrent := map[string]string{
		"id": current["id"].(string), "eventTypeId": hourID, "eventTypeTitle": "Разбор",
		"startsAt": "2026-12-07T07:00:00Z", "endsAt": "2026-12-07T08:00:00Z", "timeZone": "Europe/Moscow",
		"guestName": "Иван", "guestEmail": "ivan@example.org", "comment": "Обсудим макет",
	}
	wantLater := map[string]string{
		"id": later["id"].(string), "eventTypeId": shortID, "eventTypeTitle": "Консультация",
		"startsAt": "2026-12-07T08:30:00Z", "endsAt": "2026-12-07T09:00:00Z", "timeZone": "Europe/Moscow",
		"guestName": "Ольга", "guestEmail": "olga@example.org",
	}
	for _, tc := range []struct {
		hour, minute int
		want         []map[string]string
	}{
		{7, 15, []map[string]string{wantCurrent, wantLater}},
		{8, 0, []map[string]string{wantLater}},
		{9, 0, []map[string]string{}},
	} {
		clock.Store(time.Date(2026, 12, 7, tc.hour, tc.minute, 0, 0, time.UTC).Unix())
		var got []map[string]string
		getJSON(t, bookings+"/upcoming", &got)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("at %02d:%02d UTC: upcoming = %#v, want %#v", tc.hour, tc.minute, got, tc.want)
		}
	}
}
