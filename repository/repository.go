package repository

import (
    "todo-list-api/contract"

    "gorm.io/gorm"
)

type todoRepository struct {
    db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) contract.TodoRepository {
    return &todoRepository{db: db}
}