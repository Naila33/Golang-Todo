package main

import (
    "log"
    "net/http"
    "project-go/routes"
)

func main() {
    routes.TodoRoutes()

    log.Println("Server jalan di http://localhost:3000")
    log.Fatal(http.ListenAndServe(":3000", nil))
}
