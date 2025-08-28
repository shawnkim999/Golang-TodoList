package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shawnkim999/Golang-TodoList/models"
	"github.com/shawnkim999/Golang-TodoList/storage"
)

func GetTodos(w http.ResponseWriter, r *http.Request) {
	todos := storage.GetAllTodos()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var todo models.Todo
	err := json.NewDecoder(r.Body).Decode(&todo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	storage.AddTodo(todo)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}
