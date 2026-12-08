package booking

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ownerTimeZone    = "Europe/Moscow"
	workdayStartHour = 9
	workdayEndHour   = 18
	slotStepMinutes  = 30
)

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
	closeTime := time.Date(start.Year(), start.Month(), start.Day(), workdayEndHour, 0, 0, 0, ownerLocation)
	if !start.After(s.now) || !start.Before(s.afterLastDay) ||
		start.Weekday() == time.Saturday || start.Weekday() == time.Sunday ||
		start.Hour() < workdayStartHour || start.Minute()%slotStepMinutes != 0 || start.Second() != 0 || start.Nanosecond() != 0 ||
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
		for minutes := workdayStartHour * 60; minutes < workdayEndHour*60; minutes += slotStepMinutes {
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
			writeError(w, http.StatusNotFound, "event_type_not_found", "", "Тип встречи не найден")
			return
		}
		if err != nil {
			writeInternalError(w, "read event type", err)
			return
		}
		schedule := newSchedule(now())
		occupied, err := schedule.occupied(r.Context(), pool)
		if err != nil {
			writeInternalError(w, "read occupied slots", err)
			return
		}
		calendar := schedule.availability(duration, occupied)
		refreshAt := schedule.firstDay.AddDate(0, 0, 1)
		if len(calendar.Slots) > 0 && calendar.Slots[0].StartsAt.Before(refreshAt) {
			refreshAt = calendar.Slots[0].StartsAt
		}
		w.Header().Set("Booking-Refresh-After-Ms", strconv.FormatInt(refreshAt.Sub(schedule.now).Milliseconds(), 10))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, calendar)
	})
}
