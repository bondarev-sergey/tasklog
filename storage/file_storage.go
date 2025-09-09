package storage

import (
	"encoding/json"
	"os"
	"tasklog/task"
)

// FileStorage — хранилище в файле
type FileStorage struct {
	filename string
}

func NewFileStorage(filename string) *FileStorage {
	return &FileStorage{filename: filename}
}

func (fs *FileStorage) Save(tasks []task.Task) error {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(fs.filename, []byte(data), 0644)
}

func (fs *FileStorage) Load() ([]task.Task, error) {
	data, err := os.ReadFile(fs.filename)
	if err != nil {
		return nil, err
	}
	tasks := make([]task.Task, 0)
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}
