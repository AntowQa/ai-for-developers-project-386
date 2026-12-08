package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntowQa/ai-for-developers-project-386/api/gen/server"
	"github.com/AntowQa/ai-for-developers-project-386/api/internal/booking"
)

// Run serves the booking HTTP API until the context is cancelled.
func Run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("database pool: %w", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("database ping: %w", err)
	}

	if err := booking.Init(ctx, pool); err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("http listen: %w", err)
	}

	handler := NewHandler(pool, time.Now)
	if root := os.Getenv("WEB_ROOT"); root != "" {
		mux := http.NewServeMux()
		mux.Handle("/api/", handler)
		mux.Handle("/", http.FileServer(http.Dir(root)))
		for _, path := range []string{"/booking", "/owner", "/owner/bookings"} {
			mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
				http.ServeFile(w, r, filepath.Join(root, "index.html"))
			})
			mux.Handle("GET "+path+"/{$}", http.RedirectHandler(path, http.StatusPermanentRedirect))
		}
		handler = mux
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	fmt.Printf("Listening on http://%s\n", listener.Addr())

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-done:
		return err
	}
}

func NewHandler(pool *pgxpool.Pool, now func() time.Time) http.Handler {
	return server.Handler(&booking.Handlers{Pool: pool, Now: now})
}
