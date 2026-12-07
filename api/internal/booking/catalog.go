package booking

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Owner struct {
	DisplayName string `json:"displayName"`
	TimeZone    string `json:"timeZone"`
}

type EventType struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     *string `json:"description,omitempty"`
	DurationMinutes int     `json:"durationMinutes"`
}

type catalog struct {
	Owner      Owner       `json:"owner"`
	EventTypes []EventType `json:"eventTypes"`
}

func readEventTypes(ctx context.Context, pool *pgxpool.Pool) ([]EventType, error) {
	rows, err := pool.Query(ctx, `SELECT id, title, description, duration_minutes
		FROM event_types ORDER BY title, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[EventType])
}

func Register(mux *http.ServeMux, pool *pgxpool.Pool, now func() time.Time) {
	registerCreateEventType(mux, pool)
	registerCreateBooking(mux, pool, now)
	registerUpcoming(mux, pool, now)
	registerCalendar(mux, pool, now)
	mux.HandleFunc("GET /api/event-types", func(w http.ResponseWriter, r *http.Request) {
		events, err := readEventTypes(r.Context(), pool)
		if err != nil {
			log.Printf("read catalog: %v", err)
			http.Error(w, "catalog unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(catalog{
			Owner:      Owner{DisplayName: "Анна", TimeZone: ownerTimeZone},
			EventTypes: events,
		})
	})
}
