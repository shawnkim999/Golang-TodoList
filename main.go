package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/shawnkim999/Golang-TodoList/handlers"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/todos", handlers.GetTodos).Methods("GET")
	r.HandleFunc("/todos", handlers.CreateTodo).Methods("POST")

	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
