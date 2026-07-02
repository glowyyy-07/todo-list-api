package controller

import (
	"todo-list-api/contract"
)

type AuthController struct {
	authService contract.AuthService
}

type TodoController struct {
	todoService contract.TodoService
}

func NewAuthController(authService contract.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func NewTodoController(todoService contract.TodoService) *TodoController {
	return &TodoController{todoService: todoService}
}