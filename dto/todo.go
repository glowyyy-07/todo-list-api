package dto

import "time"

type CreateTodoRequest struct {
    Title       string `json:"title" binding:"required,min=3"`
    Description string `json:"description"`
}

type TodoResponse struct {
    ID          int       `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    IsDone      bool      `json:"is_done"`
    CreatedAt   time.Time `json:"created_at"`
}

type CreateTodoResponse struct {
    Message string       `json:"message"`
    Data    TodoResponse `json:"data"`
}

type GetAllTodosResponse struct {
    Message string         `json:"message"`
    Data    []TodoResponse `json:"data"`
}

type DeleteTodoResponse struct {
    Message string `json:"message"`
}