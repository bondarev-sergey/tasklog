package storage

import "tasklog/task"

type TaskStorage interface {
	Save(tasks []task.Task) error
	Load() ([]task.Task, error)
}
