package main

import (
    "todo-list-api/config"
    "todo-list-api/config/database"
    dbmigration "todo-list-api/database"
    "todo-list-api/controller"
    "todo-list-api/middleware"
    "todo-list-api/repository"
    "todo-list-api/service"

    "github.com/gin-gonic/gin"
)

func main() {
    config.LoadConfig()
    database.ConnectDatabase()
    dbmigration.RunMigration(database.DB)

    authRepo := repository.NewAuthRepository(database.DB)
    todoRepo := repository.NewTodoRepository(database.DB)

    authSvc := service.NewAuthService(authRepo)
    todoSvc := service.NewTodoService(todoRepo)

    authCtrl := controller.NewAuthController(authSvc)
    todoCtrl := controller.NewTodoController(todoSvc)

    r := gin.Default()

    r.POST("/api/auth/register", authCtrl.Register)
    r.POST("/api/auth/login", authCtrl.Login)

    todo := r.Group("/api/todos")
    todo.Use(middleware.AuthMiddleware())
    {
        todo.POST("", todoCtrl.CreateTodo)
        todo.GET("", todoCtrl.GetAllTodos)
        todo.DELETE("/:id", todoCtrl.DeleteTodo)
    }

    r.Run(":8080")
}