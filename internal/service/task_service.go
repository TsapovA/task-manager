package service

import (
	"fmt"
	"strings"
	"task-manager/internal/model"
	"task-manager/internal/repository"
	"time"

	"github.com/google/uuid"
)

type TaskService struct {
	repo repository.Repository
}

func NewTaskService(repo repository.Repository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Add(title, description string, due *time.Time, priority model.Priority) (model.Task, error) {
	tasks, err := s.repo.Load()
	if err != nil {
		return model.Task{}, err
	}

	task := model.Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: description,
		Done:        false,
		CreatedAt:   time.Now(),
		DueDate:     due,
		Priority:    priority,
	}

	tasks = append(tasks, task)
	if err := s.repo.Save(tasks); err != nil {
		return model.Task{}, fmt.Errorf("saving new task: %w", err)
	}
	return task, nil
}

func (s *TaskService) Complete(id string) error {
	tasks, err := s.repo.Load()
	if err != nil {
		return err
	}

	found := false
	for i, t := range tasks { // i = index, t = copy of the element
		if t.ID == id || strings.HasPrefix(t.ID, id) {
			tasks[i].Done = true // modify via index, NOT the copy 't'
			found = true
			break
		}
	}

	if !found {
		return repository.ErrNotFound
	}
	return s.repo.Save(tasks)
}

func (s *TaskService) List(onlyPending bool) ([]model.Task, error) {
	load, err := s.repo.Load()
	if err != nil {
		return nil, err
	}

	if !onlyPending {
		return load, nil
	}

	tasks := make([]model.Task, 0, len(load))
	for _, task := range load {
		if task.Done {
			continue
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (s *TaskService) Delete(id string) error {
	tasks, err := s.repo.Load()
	if err != nil {
		return err
	}

	// filtered doesn't share the underlying array with tasks
	filtered := make([]model.Task, 0, len(tasks))
	for _, task := range tasks {
		if task.ID != id && !strings.HasPrefix(task.ID, id) {
			filtered = append(filtered, task)
		}
	}

	if len(filtered) == len(tasks) {
		return repository.ErrNotFound
	}
	return s.repo.Save(filtered)
}
