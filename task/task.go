package task

import "time"

type Task struct {
	ID          int
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
}

func NewTask(id int, title, description string) *Task {
	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
	}
}

func (t *Task) Complete() {
	t.Status = "done"
}
