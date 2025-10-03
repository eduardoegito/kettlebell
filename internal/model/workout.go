package model

import "time"

type Workout struct {
	ID        int       `db:"id"`
	Date      time.Time `db:"date"`
	Reps      int       `db:"reps"`
	CreatedAt time.Time `db:"created_at"`
}
