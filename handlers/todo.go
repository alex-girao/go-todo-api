package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"go-todo-api/models"
)

var (
	todos  []models.Todo
	nextID = 1
	mu     sync.Mutex
)

func TodoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Roteia /todos/{id} vs /todos
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	hasID := len(parts) == 2 && parts[1] != ""

	switch {
	case r.Method == http.MethodGet && !hasID:
		listTodos(w)
	case r.Method == http.MethodPost && !hasID:
		createTodo(w, r)
	case r.Method == http.MethodPatch && hasID:
		id, _ := strconv.Atoi(parts[1])
		completeTodo(w, id)
	default:
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	}
}

func listTodos(w http.ResponseWriter) {
	mu.Lock()
	defer mu.Unlock()
	json.NewEncoder(w).Encode(todos)
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Title == "" {
		http.Error(w, `{"error":"title required"}`, http.StatusBadRequest)
		return
	}

	mu.Lock()
	todo := models.Todo{ID: nextID, Title: input.Title, CreatedAt: time.Now()}
	todos = append(todos, todo)
	nextID++
	mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func completeTodo(w http.ResponseWriter, id int) {
	mu.Lock()
	defer mu.Unlock()

	for i, t := range todos {
		if t.ID == id {
			todos[i].Done = true
			json.NewEncoder(w).Encode(todos[i])
			return
		}
	}
	http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
}
