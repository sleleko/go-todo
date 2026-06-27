package main

import (
	"log"
	"net/http"
	"time"

	"tasks-api/internal/handlers"
	apihttp "tasks-api/internal/http"
	"tasks-api/internal/storage"
)

func main() {
	store := storage.NewMemory()

	h := handlers.New(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/tasks", h.TasksCollection)
	mux.HandleFunc("/tasks/", h.TaskItem)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           apihttp.Logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("server listening on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
