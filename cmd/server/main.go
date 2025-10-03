package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/eduardoegito/kettlebell/internal/db"
	"github.com/eduardoegito/kettlebell/internal/handler"
)

func main() {
	db.Init()

	r := mux.NewRouter()

	r.HandleFunc("/", handler.List).Methods("GET")
	r.HandleFunc("/workouts", handler.Create).Methods("POST")
	r.HandleFunc("/report", handler.Report).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
