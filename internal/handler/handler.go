package handler

import (
	"net/http"
	"strconv"

	"github.com/alamin-alshaharia/go_todo/internal/db"
	"github.com/alamin-alshaharia/go_todo/internal/model"
	"github.com/gin-gonic/gin"
)

func CreateTodo(c *gin.Context) {
	var todo model.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `INSERT INTO todos (title, done) VALUES ($1, $2) RETURNING id`
	err := db.DB.QueryRow(query, todo.Title, todo.Done).Scan(&todo.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save todo"})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

func GetOneTodo(c *gin.Context) {
	id := c.Param("id")
	var todo model.Todo
	query := `SELECT id, title, done FROM todos WHERE id = $1`
	err := db.DB.Get(&todo, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	query := `DELETE FROM todos WHERE id = $1`
	_, err := db.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}
	c.Status(http.StatusNoContent)

}

func GetAllTodo(c *gin.Context) {

	var todos []model.Todo
	query := `SELECT id, title, done FROM todos`
	err := db.DB.Select(&todos, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch todos"})
		return
	}
	c.JSON(http.StatusOK, todos)
}
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	var todo model.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE todos SET title = $1, done = $2 WHERE id = $3`
	_, err := db.DB.Exec(query, todo.Title, todo.Done, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}

	todo.ID, _ = strconv.Atoi(id)
	c.JSON(http.StatusOK, todo)
}
