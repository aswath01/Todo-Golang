package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type todo struct {
	ID        string `json:"id"`
	Item      string `json:"Item"`
	Completed string `json:"Completed"`
}

var todos = []todo{
	{ID: "1", Item: "Book", Completed: "Done"},
	{ID: "2", Item: "Book1", Completed: "half-Done"},
	{ID: "3", Item: "Book2", Completed: "Incomplete"},
}

func getTodos(context *gin.Context) {

	context.IndentedJSON(http.StatusOK, todos)
}

func addNewTodo(context *gin.Context) {
	var newTodo todo
	if err := context.BindJSON(&newTodo); err != nil {
		return
	}
	newTodos := append(todos, newTodo)

	context.IndentedJSON(http.StatusCreated, newTodos)
}

func main() {
	server := gin.Default()

	server.GET("/todos", getTodos)

	server.POST("/todos", addNewTodo)
	server.Run("localhost:8080")
}
