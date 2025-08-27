package habits

import "time"

type Habit struct {
	ID          int       `bd:"id" json:"id"`
	UserID      int       `bd:"user_id" json:"user_id"`
	Title       string    `bd:"title" json:"title"`
	Description string    `bd:"description" json:"description"`
	CreatedAt   time.Time `bd:"created_at" json:"created_at"`
}
