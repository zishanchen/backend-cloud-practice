package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := NewMySQLTaskRepository(db)

	service := NewTaskService(repo)

	handler := NewTaskHandler(service)

	server := &http.Server{
		Addr:              ":8081",
		Handler:           routes(handler, db.PingContext),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println(
		"MySQL task API running on http://localhost:8081",
	)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func routes(handler *TaskHandler, ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()

	// Liveness only checks the HTTP process. A database outage should not
	// make an orchestrator restart every API replica.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		if err := ping(ctx); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("GET /tasks", handler.List)
	mux.HandleFunc("GET /tasks/{id}", handler.Get)
	mux.HandleFunc("POST /tasks", handler.Create)
	mux.HandleFunc("PATCH /tasks/{id}/done", handler.UpdateDone)
	return mux
}

func openDB() (*sql.DB, error) {
	dsn := os.Getenv("MYSQL_DSN")

	db, err := sql.Open(
		"mysql",
		dsn,
	)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(
		3 * time.Minute,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
