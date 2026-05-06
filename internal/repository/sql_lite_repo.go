package repository

import "task-manager/internal/model"

type SQLiteRepository struct {
}

func NewSqlLiteRepository() *SQLiteRepository {
	return &SQLiteRepository{}
}

func (r *SQLiteRepository) Load() ([]model.Task, error) {
	return []model.Task{}, nil
}

func (r *SQLiteRepository) Save([]model.Task) error {
	return nil
}

func (r *SQLiteRepository) FindById(id string) (model.Task, error) {
	return model.Task{}, nil
}
