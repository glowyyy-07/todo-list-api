package contract

import "todo-list-api/dto"

type AuthRepository interface {
    Register(username string, hashedPassword string) error
    FindUserByUsername(username string) (string, error)
}

type TodoRepository interface {
    CreateTodo(req dto.CreateTodoRequest) (dto.TodoResponse, error)
    GetAllTodos() ([]dto.TodoResponse, error)
    DeleteTodo(id int) (bool, error)
}