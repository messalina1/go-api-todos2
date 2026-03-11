package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	conn, err := pgxpool.New(ctx, "postgres://shirleyanne@localhost:5432/todos2")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	hdl := &Handler{db: conn}

	router := http.NewServeMux()
	router.HandleFunc("GET /api/v1/todos", hdl.listTodos)
	router.HandleFunc("POST /api/v1/todos", hdl.createTodo)
	router.HandleFunc("GET /api/v1/todos/{id}", hdl.getTodo)
	router.HandleFunc("PUT /api/v1/todos/{id}", hdl.updateTodo)
	router.HandleFunc("DELETE /api/v1/todos/{id}", hdl.deleteTodo)
	
	// CORS middleware
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		router.ServeHTTP(w, r)
	})

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

type Handler struct {
	db *pgxpool.Pool
}

func (h *Handler) listTodos(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(context.Background(), "SELECT id, title, completed FROM todos")
	if err != nil {
		http.Error(w, "Failed to query todos", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed); err != nil {
			http.Error(w, "Failed to scan todo", http.StatusInternalServerError)
			return
		}
		todos = append(todos, t)
	}

	// Return the list of todos as JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(todos); err != nil {
		http.Error(w, "Failed to encode todos", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) getTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}
	var t Todo
	err := h.db.QueryRow(context.Background(), "SELECT id, title, completed FROM todos WHERE id=$1", id).Scan(&t.ID, &t.Title, &t.Completed)
	if err != nil {
		http.Error(w, "Failed to query todo", http.StatusInternalServerError)
		return
	}

	// Return the todo as JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(t); err != nil {
		http.Error(w, "Failed to encode todo", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) updateTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(context.Background(), "UPDATE todos SET title=$1, completed=$2 WHERE id=$3", t.Title, t.Completed, id)
	if err != nil {
		http.Error(w, "Failed to update todo", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(context.Background(), "DELETE FROM todos WHERE id=$1", id)
	if err != nil {
		http.Error(w, "Failed to delete todo", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createTodo(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.db.QueryRow(context.Background(), "INSERT INTO todos (title, completed) VALUES ($1, $2) RETURNING id", t.Title, t.Completed).Scan(&t.ID)
	if err != nil {
		http.Error(w, "Failed to create todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(t); err != nil {
		http.Error(w, "Failed to encode todo", http.StatusInternalServerError)
		return
	}
}

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
