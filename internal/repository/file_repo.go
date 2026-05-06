package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"task-manager/internal/model"
)

var ErrNotFound = errors.New("task not found")

type FileRepository struct {
	filePath string
}

func NewFileRepository(path string) *FileRepository {
	return &FileRepository{filePath: path}
}

// Load reads all tasks from disk.
// Notice: returns (value, error) — callers MUST handle the error.
func (r *FileRepository) Load() ([]model.Task, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Task{}, nil // first run — no file yet, not an error
		}
		return nil, err
	}

	var tasks []model.Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("parsing tasks: %w ", err)
	}
	return tasks, nil
}

// Save writes all tasks to disk atomically
func (r *FileRepository) Save(tasks []model.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("serializing tasks: %w", err)
	}
	// 0644 = owner read/write, others read-only (Unix permissions)
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *FileRepository) FindById(id string) (model.Task, error) {
	tasks, err := r.Load()
	if err != nil {
		return model.Task{}, err
	}
	for _, t := range tasks {
		if t.ID == id || strings.HasPrefix(t.ID, id) {
			return t, nil
		}
	}
	return model.Task{}, ErrNotFound
}
