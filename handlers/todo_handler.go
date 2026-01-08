package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"project-go/models"
)

var todos = []models.Todo{}
var idCounter = 1

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func jsonResponse(w http.ResponseWriter, status int, res Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

// CREATE
func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var todo models.Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		jsonResponse(w, http.StatusBadRequest, Response{false, "Request tidak valid", nil})
		return
	}

	todo.ID = idCounter
	todo.CreatedAt = time.Now()
	idCounter++
	todos = append(todos, todo)

	jsonResponse(w, http.StatusCreated, Response{true, "Todo dibuat", todo})
}

// READ ALL
func GetTodos(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, Response{true, "List todo", todos})
}

// READ DETAIL
func GetTodoByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	for _, todo := range todos {
		if todo.ID == id {
			jsonResponse(w, http.StatusOK, Response{true, "Detail todo", todo})
			return
		}
	}

	jsonResponse(w, http.StatusNotFound, Response{false, "Todo tidak ditemukan", nil})
}

// UPDATE
func UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	var updated models.Todo
	json.NewDecoder(r.Body).Decode(&updated)

	for i, todo := range todos {
		if todo.ID == id {
			todos[i].Title = updated.Title
			todos[i].Description = updated.Description
			todos[i].Status = updated.Status

			jsonResponse(w, http.StatusOK, Response{true, "Todo diperbarui", todos[i]})
			return
		}
	}

	jsonResponse(w, http.StatusNotFound, Response{false, "Todo tidak ditemukan", nil})
}

// DELETE
func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	for i, todo := range todos {
		if todo.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			jsonResponse(w, http.StatusOK, Response{true, "Todo dihapus", nil})
			return
		}
	}

	jsonResponse(w, http.StatusNotFound, Response{false, "Todo tidak ditemukan", nil})
}

