# Project Overview

A simple RESTful Todo API built with Go. This project serves as a basic task management system, allowing users to create, read, update, and delete todo items.

## Technologies
- **Language:** Go (1.24+)
- **Database:** PostgreSQL
- **Driver:** [pgx/v5](https://github.com/jackc/pgx)
- **Framework:** Standard Library (`net/http`)

## Architecture
- **Entry Point:** `main.go` contains the server setup, routing, and handler logic.
- **Data Model:** A `Todo` struct defines the task structure (ID, Title, Completed).
- **API Endpoints:**
    - `GET /api/v1/todos`: List all todos.
    - `POST /api/v1/todos`: Create a new todo.
    - `GET /api/v1/todos/{id}`: Retrieve a specific todo.
    - `PUT /api/v1/todos/{id}`: Update a todo.
    - `DELETE /api/v1/todos/{id}`: Delete a todo.

# Building and Running

## Prerequisites
- Go 1.24 or higher installed.
- PostgreSQL server running locally.
- A database named `todos2` created for the user `shirleyanne`.

## Database Setup
The schema is defined in `todos.sql`. You can initialize the database using:
```bash
psql -d todos2 -f todos.sql
```

## Running the Application
To start the server:
```bash
go run main.go
```
The server will be available at `http://localhost:8080`.

## Building the Project
To compile the binary:
```bash
go build -o todos2
```

# Development Conventions

- **Standard Library:** The project leverages the built-in Go `net/http` package and the new routing capabilities introduced in recent Go versions (e.g., `r.PathValue`).
- **Database Access:** Uses `pgxpool` for efficient connection management with PostgreSQL.
- **Error Handling:** Errors are handled explicitly and returned as HTTP error responses where appropriate.
- **Coding Style:** Follows standard Go formatting conventions (`gofmt`).
