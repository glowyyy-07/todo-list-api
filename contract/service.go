package contract

import "todo-list-api/dto"

type AuthService interface {
	Register(req dto.RegisterRequest) (dto.RegisterResponse, error)
	Login(req dto.LoginRequest) (dto.LoginResponse, error)
}

type TodoService interface {
	CreateTodo(req dto.CreateTodoRequest) (dto.CreateTodoResponse, error)
	GetAllTodos() (dto.GetAllTodosResponse, error)
	DeleteTodo(id int) (dto.DeleteTodoResponse, error)
}