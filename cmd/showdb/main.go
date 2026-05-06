package main

import (
    "fmt"
    "log"
    "todo/todo"
)

func main() {
    repo, err := todo.NewTaskRepository("./todo.db")
    if err != nil {
        log.Fatal(err)
    }
    defer repo.Close()
    
    tasks, err := repo.ListTasks()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Всего задач: %d\n\n", len(tasks))
    
    for title, task := range tasks {
        status := "Не выполнена"
        if task.Completed {
            status = "Выполнена"
            if task.CompletedAt != nil {
                status += fmt.Sprintf(" (в %s)", task.CompletedAt.Format("15:04:05"))
            }
        }
        
        fmt.Printf("%s\n", title)
        fmt.Printf("Описание: %s\n", task.Description)
        fmt.Printf("Статус: %s\n", status)
        fmt.Printf("Создана: %s\n", task.CreatedAt.Format("02.01.2006 15:04:05"))
        fmt.Println()
    }
}