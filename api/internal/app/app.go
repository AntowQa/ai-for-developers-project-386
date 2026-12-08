package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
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
		dist := os.DirFS(root)
		files := http.FileServerFS(dist)
		mux := http.NewServeMux()
		mux.Handle("/api/", handler)
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
			if _, err := fs.Stat(dist, name); errors.Is(err, fs.ErrNotExist) {
				http.ServeFileFS(w, r, dist, "index.html")
				return
			}
			files.ServeHTTP(w, r)
		})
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
