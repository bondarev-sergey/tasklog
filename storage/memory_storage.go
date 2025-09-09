package storage

import (
	"tasklog/task"
)

// MemoryStorage — хранилище в памяти
type MemoryStorage struct {
	tasks []task.Task
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{tasks: make([]task.Task, 0)}
}

func (ms *MemoryStorage) Save(tasks []task.Task) error {
	ms.tasks = tasks
	return nil
}

func (ms *MemoryStorage) Load() ([]task.Task, error) {
	return ms.tasks, nil
}
