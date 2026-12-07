package booking

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type upcomingBooking struct {
	BookingConfirmation
	GuestName  string  `json:"guestName"`
	GuestEmail string  `json:"guestEmail"`
	Comment    *string `json:"comment,omitempty"`
}

func readUpcoming(ctx context.Context, pool *pgxpool.Pool, now time.Time) ([]upcomingBooking, error) {
	rows, err := pool.Query(ctx, `SELECT b.id, b.event_type_id, t.title, b.starts_at, b.ends_at,
		       b.guest_name, b.guest_email, b.comment
		FROM bookings b JOIN event_types t ON t.id = b.event_type_id
		WHERE b.ends_at > $1 ORDER BY b.starts_at`, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (upcomingBooking, error) {
		var b upcomingBooking
		err := row.Scan(&b.ID, &b.EventTypeID, &b.EventTypeTitle, &b.StartsAt, &b.EndsAt,
			&b.GuestName, &b.GuestEmail, &b.Comment)
		b.StartsAt, b.EndsAt = b.StartsAt.UTC(), b.EndsAt.UTC()
		b.TimeZone = ownerTimeZone
		return b, err
	})
}

func registerUpcoming(mux *http.ServeMux, pool *pgxpool.Pool, now func() time.Time) {
	mux.HandleFunc("GET /api/bookings/upcoming", func(w http.ResponseWriter, r *http.Request) {
		asOf := now()
		bookings, err := readUpcoming(r.Context(), pool, asOf)
		if err != nil {
			log.Printf("read upcoming bookings: %v", err)
			http.Error(w, "bookings unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Date", asOf.UTC().Format(http.TimeFormat))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, bookings)
	})
}
