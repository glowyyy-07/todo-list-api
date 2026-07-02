package controller

import (
	"net/http"
	"strconv"
	"todo-list-api/dto"

	"github.com/gin-gonic/gin"
)

func (tc *TodoController) CreateTodo(c *gin.Context) {
    var req dto.CreateTodoRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Validasi gagal",
            "errors": gin.H{
                "title": "Title wajib diisi dan minimal 3 karakter",
            },
        })
        return
    }

    response, err := tc.todoService.CreateTodo(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, response)
}

func (tc *TodoController) GetAllTodos(c *gin.Context) {
	response, err := tc.todoService.GetAllTodos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (tc *TodoController) DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID tidak valid"})
		return
	}

	response, err := tc.todoService.DeleteTodo(id)
	if err != nil {
		if err.Error() == "Todo tidak ditemukan" {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}