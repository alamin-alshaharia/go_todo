package handler

import "github.com/gin-gonic/gin"

func SetupRoute() *gin.Engine {
	r := gin.Default()
	r.POST("/todos", CreateTodo)
	r.GET("/todos", GetAllTodo)
	r.GET("/todos/:id", GetOneTodo)
	r.PUT("/todos/:id", UpdateTodo)
	r.DELETE("/todos/:id", DeleteTodo)
	return r
}
