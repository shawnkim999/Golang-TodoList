package storage

import "github.com/shawnkim999/Golang-TodoList/models"

var todos []models.Todo
var nextID int = 1

func GetAllTodos() []models.Todo {
	return todos
}

func AddTodo(todo models.Todo) {
	todo.ID = nextID
	nextID++
	todos = append(todos, todo)
}
