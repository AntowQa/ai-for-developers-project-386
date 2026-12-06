package booking

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ownerTimeZone = "Europe/Moscow"

var ownerLocation = func() *time.Location {
	location, err := time.LoadLocation(ownerTimeZone)
	if err != nil {
		panic(err)
	}
	return location
}()

type Slot struct {
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
}

type availability struct {
	FromDate    string `json:"fromDate"`
	ThroughDate string `json:"throughDate"`
	TimeZone    string `json:"timeZone"`
	Slots       []Slot `json:"slots"`
}

type schedule struct {
	now          time.Time
	firstDay     time.Time
	afterLastDay time.Time
}

func newSchedule(now time.Time) schedule {
	y, m, d := now.In(ownerLocation).Date()
	first := time.Date(y, m, d, 0, 0, 0, 0, ownerLocation)
	return schedule{now: now, firstDay: first, afterLastDay: first.AddDate(0, 0, 14)}
}

func (s schedule) slot(start time.Time, durationMinutes int) (Slot, bool) {
	start = start.In(ownerLocation)
	end := start.Add(time.Duration(durationMinutes) * time.Minute)
	closeTime := time.Date(start.Year(), start.Month(), start.Day(), 18, 0, 0, 0, ownerLocation)
	if !start.After(s.now) || !start.Before(s.afterLastDay) ||
		start.Weekday() == time.Saturday || start.Weekday() == time.Sunday ||
		start.Hour() < 9 || start.Minute()%30 != 0 || start.Second() != 0 || start.Nanosecond() != 0 ||
		end.After(closeTime) {
		return Slot{}, false
	}
	return Slot{StartsAt: start.UTC(), EndsAt: end.UTC()}, true
}

func (s schedule) availability(duration int, occupied []Slot) availability {
	result := availability{
		FromDate:    s.firstDay.Format(time.DateOnly),
		ThroughDate: s.afterLastDay.AddDate(0, 0, -1).Format(time.DateOnly),
		TimeZone:    ownerTimeZone,
		Slots:       []Slot{},
	}
	for day := s.firstDay; day.Before(s.afterLastDay); day = day.AddDate(0, 0, 1) {
		for minutes := 9 * 60; minutes < 18*60; minutes += 30 {
			start := day.Add(time.Duration(minutes) * time.Minute)
			for len(occupied) > 0 && !occupied[0].EndsAt.After(start) {
				occupied = occupied[1:]
			}
			slot, ok := s.slot(start, duration)
			if ok && (len(occupied) == 0 || !occupied[0].StartsAt.Before(slot.EndsAt)) {
				result.Slots = append(result.Slots, slot)
			}
		}
	}
	return result
}

func (s schedule) occupied(ctx context.Context, pool *pgxpool.Pool) ([]Slot, error) {
	rows, err := pool.Query(ctx, `SELECT starts_at, ends_at FROM bookings
		WHERE tstzrange(starts_at, ends_at, '[)') && tstzrange($1, $2, '[)')
		ORDER BY starts_at`, s.firstDay, s.afterLastDay)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Slot])
}

func registerCalendar(mux *http.ServeMux, pool *pgxpool.Pool, now func() time.Time) {
	mux.HandleFunc("GET /api/event-types/{id}/slots", func(w http.ResponseWriter, r *http.Request) {
		var duration int
		err := pool.QueryRow(r.Context(), "SELECT duration_minutes FROM event_types WHERE id=$1", r.PathValue("id")).Scan(&duration)
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "event_type_not_found", "message": "Тип встречи не найден"})
			return
		}
		if err != nil {
			log.Printf("read event type: %v", err)
			http.Error(w, "calendar unavailable", http.StatusInternalServerError)
			return
		}
		schedule := newSchedule(now())
		occupied, err := schedule.occupied(r.Context(), pool)
		if err != nil {
			log.Printf("read occupied slots: %v", err)
			http.Error(w, "calendar unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(schedule.availability(duration, occupied))
	})
}
