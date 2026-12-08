package booking

import (
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingConfirmation struct {
	ID             string `json:"id"`
	EventTypeID    string `json:"eventTypeId"`
	EventTypeTitle string `json:"eventTypeTitle"`
	Slot
	TimeZone string `json:"timeZone"`
}

// time.Parse also accepts one-digit hours, decimal commas and out-of-range offsets.
var rfc3339Start = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

type bookingRequest struct {
	eventID              string
	start                time.Time
	name, email, comment string
}

func readBooking(w http.ResponseWriter, r *http.Request) (bookingRequest, bool) {
	var b bookingRequest
	fields, ok := readObject(w, r)
	if !ok {
		return b, false
	}
	b.eventID, ok = stringField(fields, "eventTypeId")
	if !ok || strings.TrimSpace(b.eventID) == "" {
		invalidField(w, "eventTypeId", "Выберите тип встречи")
		return b, false
	}
	startText, ok := stringField(fields, "startsAt")
	start, err := time.Parse(time.RFC3339, startText)
	parts := rfc3339Start.FindStringSubmatch(startText)
	if !ok || err != nil || parts == nil {
		invalidField(w, "startsAt", "Укажите дату и время с часовым поясом")
		return b, false
	}
	// Go truncates a fraction beyond nanoseconds. Inspect the input before accepting a grid start.
	if strings.ContainsAny(parts[1], "123456789") {
		invalidSlot(w)
		return b, false
	}
	b.start = start
	name, ok := stringField(fields, "guestName")
	b.name = strings.TrimSpace(name)
	if !ok || b.name == "" {
		invalidField(w, "guestName", "Введите имя")
		return b, false
	}
	email, ok := stringField(fields, "guestEmail")
	b.email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(b.email)
	if !ok || err != nil || addr.Address != b.email {
		invalidField(w, "guestEmail", "Проверьте email")
		return b, false
	}
	if _, present := fields["comment"]; present {
		comment, ok := stringField(fields, "comment")
		if !ok {
			invalidField(w, "comment", "Введите комментарий текстом")
			return b, false
		}
		b.comment = strings.TrimSpace(comment)
	}
	return b, true
}

func invalidSlot(w http.ResponseWriter) {
	writeError(w, http.StatusUnprocessableEntity, "invalid_slot", "startsAt", "Выберите время из календаря")
}

func registerCreateBooking(mux *http.ServeMux, pool *pgxpool.Pool, now func() time.Time) {
	mux.HandleFunc("POST /api/bookings", func(w http.ResponseWriter, r *http.Request) {
		b, ok := readBooking(w, r)
		if !ok {
			return
		}
		confirmation := BookingConfirmation{EventTypeID: b.eventID, TimeZone: ownerTimeZone}
		var duration int
		err := pool.QueryRow(r.Context(), "SELECT title, duration_minutes FROM event_types WHERE id=$1", b.eventID).Scan(&confirmation.EventTypeTitle, &duration)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "event_type_not_found", "", "Тип встречи не найден")
			return
		}
		if err != nil {
			writeInternalError(w, "read event type", err)
			return
		}
		confirmation.Slot, ok = newSchedule(now()).slot(b.start, duration)
		if !ok {
			invalidSlot(w)
			return
		}
		err = pool.QueryRow(r.Context(), `INSERT INTO bookings(event_type_id, starts_at, ends_at, guest_name, guest_email, comment)
            VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')) RETURNING id`, b.eventID, confirmation.StartsAt, confirmation.EndsAt, b.name, b.email, b.comment).Scan(&confirmation.ID)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" && pgErr.ConstraintName == "bookings_no_overlap" {
			writeError(w, http.StatusConflict, "slot_conflict", "", "Это время уже занято. Выберите другой слот")
			return
		}
		if err != nil {
			writeInternalError(w, "create booking", err)
			return
		}
		writeJSON(w, http.StatusCreated, confirmation)
	})
}
