package repository

import (
    "todo-list-api/database"
    "todo-list-api/dto"
)

func (r *todoRepository) CreateTodo(req dto.CreateTodoRequest) (dto.TodoResponse, error) {
    todo := database.Todo{
        Title:       req.Title,
        Description: req.Description,
    }

    err := r.db.Create(&todo).Error
    if err != nil {
        return dto.TodoResponse{}, err
    }

    return dto.TodoResponse{
        ID:          todo.ID,
        Title:       todo.Title,
        Description: todo.Description,
        IsDone:      todo.IsDone,
        CreatedAt:   todo.CreatedAt,
    }, nil
}

func (r *todoRepository) GetAllTodos() ([]dto.TodoResponse, error) {
    var todos []database.Todo

    err := r.db.Order("id ASC").Find(&todos).Error
    if err != nil {
        return nil, err
    }

    var result []dto.TodoResponse
    for _, t := range todos {
        result = append(result, dto.TodoResponse{
            ID:          t.ID,
            Title:       t.Title,
            Description: t.Description,
            IsDone:      t.IsDone,
            CreatedAt:   t.CreatedAt,
        })
    }

    if result == nil {
        result = []dto.TodoResponse{}
    }

    return result, nil
}

func (r *todoRepository) DeleteTodo(id int) (bool, error) {
    result := r.db.Delete(&database.Todo{}, id)

    if result.Error != nil {
        return false, result.Error
    }

    if result.RowsAffected == 0 {
        return false, nil
    }

    return true, nil
}