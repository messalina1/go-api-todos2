package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	// Using the URL from main.go as requested
	testDB, err = pgxpool.New(ctx, "postgres://shirleyanne@localhost:5432/todos2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer testDB.Close()

	os.Exit(m.Run())
}

func setupTest(t *testing.T) {
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE todos RESTART IDENTITY")
	if err != nil {
		t.Fatalf("Failed to truncate table: %v", err)
	}
}

func TestCreateAndGetTodo(t *testing.T) {
	setupTest(t)
	hdl := &Handler{db: testDB}

	// Create a todo
	todoReq := Todo{Title: "Test Todo", Completed: false}
	body, _ := json.Marshal(todoReq)
	req := httptest.NewRequest("POST", "/api/v1/todos", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	hdl.createTodo(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rr.Code)
	}

	var created Todo
	json.NewDecoder(rr.Body).Decode(&created)
	if created.Title != todoReq.Title {
		t.Errorf("Expected title %s, got %s", todoReq.Title, created.Title)
	}
	if created.ID == 0 {
		t.Error("Expected non-zero ID")
	}

	// Get the created todo
	req = httptest.NewRequest("GET", "/api/v1/todos/1", nil)
	req.SetPathValue("id", fmt.Sprintf("%d", created.ID))
	rr = httptest.NewRecorder()

	hdl.getTodo(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	var fetched Todo
	json.NewDecoder(rr.Body).Decode(&fetched)
	if fetched.ID != created.ID || fetched.Title != created.Title {
		t.Errorf("Fetched todo does not match created todo")
	}
}

func TestListTodos(t *testing.T) {
	setupTest(t)
	hdl := &Handler{db: testDB}

	// Insert some todos
	_, _ = testDB.Exec(context.Background(), "INSERT INTO todos (title, completed) VALUES ('Todo 1', false), ('Todo 2', true)")

	req := httptest.NewRequest("GET", "/api/v1/todos", nil)
	rr := httptest.NewRecorder()

	hdl.listTodos(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	var todos []Todo
	json.NewDecoder(rr.Body).Decode(&todos)
	if len(todos) != 2 {
		t.Errorf("Expected 2 todos, got %d", len(todos))
	}
}

func TestUpdateTodo(t *testing.T) {
	setupTest(t)
	hdl := &Handler{db: testDB}

	// Insert a todo
	var id int
	err := testDB.QueryRow(context.Background(), "INSERT INTO todos (title, completed) VALUES ('Old Title', false) RETURNING id").Scan(&id)
	if err != nil {
		t.Fatalf("Failed to insert todo: %v", err)
	}

	updateReq := Todo{Title: "New Title", Completed: true}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PUT", "/api/v1/todos/1", bytes.NewReader(body))
	req.SetPathValue("id", fmt.Sprintf("%d", id))
	rr := httptest.NewRecorder()

	hdl.updateTodo(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("Expected status 204, got %d", rr.Code)
	}

	// Verify update
	var t2 Todo
	err = testDB.QueryRow(context.Background(), "SELECT id, title, completed FROM todos WHERE id=$1", id).Scan(&t2.ID, &t2.Title, &t2.Completed)
	if err != nil {
		t.Fatalf("Failed to fetch todo: %v", err)
	}
	if t2.Title != "New Title" || t2.Completed != true {
		t.Errorf("Update failed: %+v", t2)
	}
}

func TestDeleteTodo(t *testing.T) {
	setupTest(t)
	hdl := &Handler{db: testDB}

	// Insert a todo
	var id int
	_ = testDB.QueryRow(context.Background(), "INSERT INTO todos (title, completed) VALUES ('Delete Me', false) RETURNING id").Scan(&id)

	req := httptest.NewRequest("DELETE", "/api/v1/todos/1", nil)
	req.SetPathValue("id", fmt.Sprintf("%d", id))
	rr := httptest.NewRecorder()

	hdl.deleteTodo(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("Expected status 204, got %d", rr.Code)
	}

	// Verify deletion
	var count int
	testDB.QueryRow(context.Background(), "SELECT count(*) FROM todos WHERE id=$1", id).Scan(&count)
	if count != 0 {
		t.Error("Todo was not deleted")
	}
}
