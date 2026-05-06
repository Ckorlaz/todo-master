package main

import (
    "fmt"
    "log"
    "todo/http"
    "todo/todo"
)

func main() {
    // Используем файловое хранилище вместо SQLite
    repo, err := todo.NewFileRepository("./tasks.json")
    if err != nil {
        log.Fatal("Failed to create repository:", err)
    }
    
    todoList := todo.NewListFromRepo(repo)
    httpHandlers := http.NewHTTPHandlers(todoList)
    httpServer := http.NewHTTPServer(httpHandlers)
    
    fmt.Println("Server starting on http://localhost:9091")
    fmt.Println("Tasks saved to: tasks.json")
    
    if err := httpServer.StartServer(); err != nil {
        fmt.Println("failed to start http server:", err)
    }
}