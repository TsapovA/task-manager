package repository

import "task-manager/internal/model"

type Repository interface {
	Load() ([]model.Task, error)
	Save([]model.Task) error
	FindById(id string) (model.Task, error)
}
