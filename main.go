package main

import (
	"log"
	"net/http"

	"go-todo-api/handlers"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/todos", handlers.TodoHandler)
	mux.HandleFunc("/todos/", handlers.TodoHandler)

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
