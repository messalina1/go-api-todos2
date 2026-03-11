<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface Todo {
  id: number
  title: string
  completed: boolean
}

const todos = ref<Todo[]>([])
const newTodoTitle = ref('')
const API_URL = 'http://localhost:8080/api/v1/todos'

const fetchTodos = async () => {
  try {
    const response = await fetch(API_URL)
    if (response.ok) {
      todos.value = await response.json() || []
    }
  } catch (error) {
    console.error('Error fetching todos:', error)
  }
}

const addTodo = async () => {
  if (!newTodoTitle.value.trim()) return

  try {
    const response = await fetch(API_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: newTodoTitle.value, completed: false })
    })

    if (response.ok) {
      const todo = await response.json()
      todos.value.push(todo)
      newTodoTitle.value = ''
    }
  } catch (error) {
    console.error('Error adding todo:', error)
  }
}

const toggleTodo = async (todo: Todo) => {
  try {
    const response = await fetch(`${API_URL}/${todo.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...todo, completed: !todo.completed })
    })

    if (response.ok) {
      todo.completed = !todo.completed
    }
  } catch (error) {
    console.error('Error updating todo:', error)
  }
}

const removeTodo = async (id: number) => {
  try {
    const response = await fetch(`${API_URL}/${id}`, {
      method: 'DELETE'
    })

    if (response.ok) {
      todos.value = todos.value.filter(t => t.id !== id)
    }
  } catch (error) {
    console.error('Error deleting todo:', error)
  }
}

onMounted(fetchTodos)
</script>

<template>
  <div class="container">
    <header>
      <h1>Todo App</h1>
    </header>
    
    <main>
      <div class="add-todo">
        <label for="new-todo-input" class="sr-only">Add a new todo</label>
        <input 
          id="new-todo-input"
          v-model="newTodoTitle" 
          @keyup.enter="addTodo"
          placeholder="Add a new todo" 
          type="text"
        />
        <button class="primary-btn" @click="addTodo">Add</button>
      </div>

      <ul aria-label="Todo items list">
        <li v-for="todo in todos" :key="todo.id" :class="{ completed: todo.completed }">
          <label class="todo-item-label">
            <input 
              type="checkbox" 
              :checked="todo.completed" 
              @change="toggleTodo(todo)"
            />
            <span>{{ todo.title }}</span>
          </label>
          <button class="delete-btn" @click="removeTodo(todo.id)">Delete</button>
        </li>
      </ul>
      <p v-if="todos.length === 0" class="empty-msg">No todos yet. Add one above!</p>
    </main>
  </div>
</template>

<style scoped>
:root {
  --bg-color: #ffffff;
  --text-color: #213547;
  --item-bg: #f0f2f5;
  --item-border: #e0e0e0;
  --completed-text: #666666;
  --primary-btn-bg: #1e7e34;
  --primary-btn-text: #ffffff;
  --delete-btn-bg: #bd2130;
  --delete-btn-text: #ffffff;
  --input-border: #767676;
  --focus-outline: #2c5697;
}

@media (prefers-color-scheme: dark) {
  :root {
    --bg-color: #1a1a1a;
    --text-color: #f0f0f0;
    --item-bg: #2d2d2d;
    --item-border: #444444;
    --completed-text: #9e9e9e;
    --primary-btn-bg: #42b883;
    --primary-btn-text: #000000;
    --delete-btn-bg: #ff4d4d;
    --delete-btn-text: #000000;
    --input-border: #999999;
    --focus-outline: #646cff;
  }
}

.container {
  max-width: 600px;
  margin: 0 auto;
  padding: 2rem;
  background-color: var(--bg-color);
  color: var(--text-color);
  min-height: 100vh;
  box-sizing: border-box;
}

h1 {
  text-align: center;
  font-size: 2.5rem;
  margin-top: 0;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.add-todo {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
}

input[type="text"] {
  flex: 1;
  padding: 12px;
  font-size: 1rem;
  background-color: var(--bg-color);
  color: var(--text-color);
  border: 2px solid var(--input-border);
  border-radius: 6px;
}

input[type="text"]:focus {
  outline: 3px solid var(--focus-outline);
  outline-offset: 2px;
}

button {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 1rem;
  font-weight: 600;
  transition: opacity 0.2s;
}

button:hover {
  opacity: 0.9;
}

button:focus-visible {
  outline: 3px solid var(--focus-outline);
  outline-offset: 2px;
}

.primary-btn {
  background-color: var(--primary-btn-bg);
  color: var(--primary-btn-text);
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px;
  background-color: var(--item-bg);
  border: 1px solid var(--item-border);
  margin-bottom: 8px;
  border-radius: 6px;
}

li.completed span {
  text-decoration: line-through;
  color: var(--completed-text);
}

.todo-item-label {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  flex: 1;
  font-size: 1.1rem;
}

input[type="checkbox"] {
  width: 20px;
  height: 20px;
  cursor: pointer;
}

input[type="checkbox"]:focus-visible {
  outline: 3px solid var(--focus-outline);
  outline-offset: 2px;
}

.delete-btn {
  background-color: var(--delete-btn-bg);
  color: var(--delete-btn-text);
  padding: 8px 14px;
  font-size: 0.9rem;
}

.empty-msg {
  text-align: center;
  margin-top: 2rem;
  color: var(--completed-text);
}
</style>
