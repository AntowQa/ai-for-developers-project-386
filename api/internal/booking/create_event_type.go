package booking

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var eventTypeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func registerCreateEventType(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("POST /api/event-types", func(w http.ResponseWriter, r *http.Request) {
		fields, ok := readObject(w, r)
		if !ok {
			return
		}
		id, ok := stringField(fields, "id")
		if !ok || !eventTypeIDPattern.MatchString(id) {
			invalidField(w, "id", "Введите от 1 до 64 латинских букв, цифр, дефисов или подчёркиваний")
			return
		}
		title, ok := stringField(fields, "title")
		if !ok || strings.TrimSpace(title) == "" {
			invalidField(w, "title", "Введите название")
			return
		}
		event := EventType{ID: id, Title: strings.TrimSpace(title)}
		if err := json.Unmarshal(fields["durationMinutes"], &event.DurationMinutes); err != nil || event.DurationMinutes < 1 || event.DurationMinutes > 540 {
			invalidField(w, "durationMinutes", "Укажите целое число от 1 до 540")
			return
		}
		if _, present := fields["description"]; present {
			description, ok := stringField(fields, "description")
			if !ok {
				invalidField(w, "description", "Укажите описание текстом")
				return
			}
			event.Description = &description
		}
		result, err := pool.Exec(r.Context(), `INSERT INTO event_types (id, title, duration_minutes, description)
			VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`, event.ID, event.Title, event.DurationMinutes, event.Description)
		if err != nil {
			writeInternalError(w, "create event type", err)
			return
		}
		if result.RowsAffected() == 0 {
			writeError(w, http.StatusConflict, "event_type_id_conflict", "id", "Этот ID типа встречи уже занят")
			return
		}
		writeJSON(w, http.StatusCreated, event)
	})
}
