package habits

import "github.com/jmoiron/sqlx"

type HabitService struct {
	repo *HabitRepository
}

func NewHabitService(db *sqlx.DB) *HabitService {
	return &HabitService{repo: NewHabitRepository(db)}
}

func (h *HabitService) CreateHabit(userID int, title, description string) (*Habit, error) {
	habit := &Habit{
		UserID:      userID,
		Title:       title,
		Description: description,
	}
	err := h.repo.CreateHabit(habit)
	return habit, err
}

func (h *HabitService) GetUsersHabits(userID int) ([]Habit, error) {
	return s.repo.GetUsersHabits(userID)
}

func (h *HabitService) GetAllHabit() (*Habit, error) {
	return s.repo.GetAllHabit()
}

func (h *HabitService) DeleteHabit(habitID, userID int64, isAdmin bool) error {
	return s.repo.DeleteHabit(habitID, userID, isAdmin)
}
