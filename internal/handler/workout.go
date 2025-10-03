package handler

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/eduardoegito/kettlebell/internal/db"
	"github.com/eduardoegito/kettlebell/internal/model"
)

var tmpl = template.Must(template.ParseFiles(
	"internal/tmpl/layout.html",
	"internal/tmpl/list.html",
	"internal/tmpl/form.html",
))

// List shows recent workouts, sorted by date desc
func List(w http.ResponseWriter, r *http.Request) {
	var workouts []model.Workout
	err := db.DB.Select(&workouts, "SELECT * FROM workouts ORDER BY date DESC, id DESC")
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	tmpl.ExecuteTemplate(w, "layout", struct {
		Title     string
		Workouts  []model.Workout
		ShowForm  bool
	}{Title: "Kettlebell Swings", Workouts: workouts, ShowForm: true})
}

// Create inserts a new workout
func Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	dateStr := r.FormValue("date")
	repsStr := r.FormValue("reps")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date", http.StatusBadRequest)
		return
	}
	reps, err := strconv.Atoi(repsStr)
	if err != nil || reps <= 0 {
		http.Error(w, "invalid reps", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec(`INSERT INTO workouts (date, reps) VALUES ($1, $2)`, date, reps)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
