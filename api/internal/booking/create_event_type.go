package booking

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func registerCreateEventType(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("POST /api/event-types", func(w http.ResponseWriter, r *http.Request) {
		fields, ok := readObject(w, r)
		if !ok {
			return
		}
		title, ok := stringField(fields, "title")
		if !ok || strings.TrimSpace(title) == "" {
			invalidField(w, "title", "Введите название")
			return
		}
		event := EventType{Title: strings.TrimSpace(title)}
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
		err := pool.QueryRow(r.Context(), `INSERT INTO event_types (title, duration_minutes, description)
   VALUES ($1,$2,$3) RETURNING id`, event.Title, event.DurationMinutes, event.Description).Scan(&event.ID)
		if err != nil {
			log.Printf("create event type: %v", err)
			http.Error(w, "could not create event type", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, event)
	})
}
