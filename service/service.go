package service

import (
	"todo-list-api/contract"
)

type authService struct {
	authRepo contract.AuthRepository
}

func NewAuthService(authRepo contract.AuthRepository) contract.AuthService {
	return &authService{authRepo: authRepo}
}

type todoService struct {
	todoRepo contract.TodoRepository
}

func NewTodoService(todoRepo contract.TodoRepository) contract.TodoService {
	return &todoService{todoRepo: todoRepo}
}