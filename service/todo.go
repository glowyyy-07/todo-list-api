package service

import (
	"errors"
	"strings"
	"todo-list-api/dto"
)

func (s *todoService) CreateTodo(req dto.CreateTodoRequest) (dto.CreateTodoResponse, error) {
    req.Title = strings.TrimSpace(req.Title)
    req.Description = strings.TrimSpace(req.Description)

    todo, err := s.todoRepo.CreateTodo(req)
    if err != nil {
        return dto.CreateTodoResponse{}, errors.New("Gagal menyimpan todo")
    }

    return dto.CreateTodoResponse{
        Message: "Todo berhasil dibuat",
        Data:    todo,
    }, nil
}

func (s *todoService) GetAllTodos() (dto.GetAllTodosResponse, error) {
	todos, err := s.todoRepo.GetAllTodos()
	if err != nil {
		return dto.GetAllTodosResponse{}, errors.New("Gagal mengambil data todo")
	}

	if len(todos) == 0 {
		return dto.GetAllTodosResponse{
			Message: "Belum ada todo",
			Data:    []dto.TodoResponse{},
		}, nil
	}

	return dto.GetAllTodosResponse{
		Message: "Daftar todo berhasil diambil",
		Data:    todos,
	}, nil
}

func (s *todoService) DeleteTodo(id int) (dto.DeleteTodoResponse, error) {
	found, err := s.todoRepo.DeleteTodo(id)
	if err != nil {
		return dto.DeleteTodoResponse{}, errors.New("Gagal menghapus todo")
	}

	if !found {
		return dto.DeleteTodoResponse{}, errors.New("Todo tidak ditemukan")
	}

	return dto.DeleteTodoResponse{
		Message: "Todo berhasil dihapus",
	}, nil
}