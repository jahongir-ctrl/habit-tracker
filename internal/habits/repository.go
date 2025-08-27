package habits

import (
	"errors"
	"github.com/jmoiron/sqlx"
)

type HabitRepository struct {
	db *sqlx.DB
}

// NewHabitRepository - добавляет новую привычку в базу данных

func NewHabitRepository(db *sqlx.DB) *HabitRepository {
	return &HabitRepository{db: db}
}

// CreateHabit - добавляет новую привычку в БД

func (r *HabitRepository) CreateHabit(h *Habit) error {
	query := `	
INSERT INTO habits(user_id, title, description, created_at)
VALUES (?, ?, ?, ?)
RETURNING id, created_at
`
	return r.db.QueryRow(query, h.UserID, h.Title, h.Description).Scan(&h.ID, &h.CreatedAt)
}

// GetUserByID - возвращает привычки конкретнего пользователя

func (r *HabitRepository) GetHabitByUserID(userID int64) ([]Habit, error) {
	var habits []Habit
	err := r.db.Get(&habits, "SELECT * FROM habits WHERE user_id = $1 ORDER BY created_at DESC", userID)
	return habits, err
}

// GetAllHabits - возвращает все привычки (для Админа)

func (r *HabitRepository) GetAllHabits() ([]Habit, error) {
	var habits []Habit
	err := r.db.Select(&habits, "SELECT * FROM habits ORDER BY created_at DESC")
	return habits, err
}

// DeleteHabit - удаляет привычку по ID

func (r *HabitRepository) DeleteHabit(habitID, userID int64, isAdmin bool) error {
	if isAdmin {
		_, err := r.db.Exec("DELETE FROM habits WHERE id = $1", habitID)
		return err
	}
	res, err := r.db.Exec("DELETE FROM habits WHERE id = $1 AND user_id = $2", habitID, userID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if affected == 0 {
		return errors.New("Habit not found or not allowed")
	}
	return nil
}

// UpdateHabit - обновляет уже существующую привычку

//func (r *HabitRepository) UpdateHabit(habit *Habit) error {
//	var habits []Habit
//	err := r.db.
//}
