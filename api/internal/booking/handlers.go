package booking

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntowQa/ai-for-developers-project-386/api/internal/health"
)

type Handlers struct {
	Pool *pgxpool.Pool
	Now  func() time.Time
}

func (h *Handlers) CheckHealth(w http.ResponseWriter, r *http.Request) {
	health.Handler(h.Pool)(w, r)
}
