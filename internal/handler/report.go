package handler

import (
	"net/http"
	"time"

	"github.com/eduardoegito/kettlebell/internal/db"
	"github.com/eduardoegito/kettlebell/internal/model"
)

// Report shows total reps per day within a period
func Report(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	layout := "2006-01-02"
	start, _ := time.Parse(layout, startStr)
	end, _ := time.Parse(layout, endStr)

	var rows []struct {
		Date  time.Time `db:"date"`
		Total int       `db:"total"`
	}
	err := db.DB.Select(&rows, `
		SELECT date, SUM(reps) AS total
		FROM workouts
		WHERE date BETWEEN $1 AND $2
		GROUP BY date
		ORDER BY date
	`, start, end)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", struct {
		Title    string
		Workouts []model.Workout // unused, we will use rows in the template
		ShowForm bool
	}{
		Title:    "Relatório",
		ShowForm: false,
	})
}
