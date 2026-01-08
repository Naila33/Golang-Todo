package routes

import (
    "net/http"
    "project-go/handlers"
)

func TodoRoutes() {
    http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            handlers.GetTodos(w, r)
        case http.MethodPost:
            handlers.CreateTodo(w, r)
        default:
            w.WriteHeader(http.StatusMethodNotAllowed)
        }
    })

    http.HandleFunc("/todo", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            handlers.GetTodoByID(w, r)
        case http.MethodPut:
            handlers.UpdateTodo(w, r)
        case http.MethodDelete:
            handlers.DeleteTodo(w, r)
        default:
            w.WriteHeader(http.StatusMethodNotAllowed)
        }
    })
}
