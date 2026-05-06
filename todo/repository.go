package todo

import (
    "database/sql"
    
    "github.com/jmoiron/sqlx"
    _ "modernc.org/sqlite"
)

type TaskRepository struct {
    db *sqlx.DB
}

func NewTaskRepository(dbPath string) (*TaskRepository, error) {
    db, err := sqlx.Connect("sqlite", dbPath)
    if err != nil {
        return nil, err
    }

    _, err = db.Exec("PRAGMA foreign_keys = ON")
    if err != nil {
        return nil, err
    }

    err = createTable(db)
    if err != nil {
        return nil, err
    }
    
    return &TaskRepository{db: db}, nil
}

func createTable(db *sqlx.DB) error {
    query := `
    CREATE TABLE IF NOT EXISTS tasks (
        title VARCHAR(255) PRIMARY KEY,
        description TEXT NOT NULL,
        completed BOOLEAN NOT NULL DEFAULT 0,
        created_at DATETIME NOT NULL,
        completed_at DATETIME
    )
    `
    _, err := db.Exec(query)
    return err
}

func (r *TaskRepository) Close() error {
    return r.db.Close()
}

func (r *TaskRepository) AddTask(task Task) error {
    query := `
    INSERT INTO tasks (title, description, completed, created_at, completed_at)
    VALUES (?, ?, ?, ?, ?)
    `
    _, err := r.db.Exec(query, task.Title, task.Description, task.Completed, task.CreatedAt, task.CompletedAt)
    if err != nil {
        if err.Error() == "UNIQUE constraint failed: tasks.title" {
            return ErrTaskAlreadyExists
        }
        return err
    }
    return nil
}

func (r *TaskRepository) GetTask(title string) (Task, error) {
    var task Task
    query := `SELECT title, description, completed, created_at, completed_at FROM tasks WHERE title = ?`
    err := r.db.Get(&task, query, title)
    if err == sql.ErrNoRows {
        return Task{}, ErrTaskNotFound
    }
    if err != nil {
        return Task{}, err
    }
    return task, nil
}

func (r *TaskRepository) ListTasks() (map[string]Task, error) {
    var tasks []Task
    query := `SELECT title, description, completed, created_at, completed_at FROM tasks ORDER BY created_at DESC`
    err := r.db.Select(&tasks, query)
    if err != nil {
        return nil, err
    }
    
    result := make(map[string]Task, len(tasks))
    for _, task := range tasks {
        result[task.Title] = task
    }
    return result, nil
}

func (r *TaskRepository) ListUncompletedTasks() (map[string]Task, error) {
    var tasks []Task
    query := `SELECT title, description, completed, created_at, completed_at FROM tasks WHERE completed = 0 ORDER BY created_at DESC`
    err := r.db.Select(&tasks, query)
    if err != nil {
        return nil, err
    }
    
    result := make(map[string]Task, len(tasks))
    for _, task := range tasks {
        result[task.Title] = task
    }
    return result, nil
}


func (r *TaskRepository) CompleteTask(title string) (Task, error) {
    tx, err := r.db.Beginx()
    if err != nil {
        return Task{}, err
    }
    defer tx.Rollback()

    var task Task
    getQuery := `SELECT title, description, completed, created_at, completed_at FROM tasks WHERE title = ?`
    err = tx.Get(&task, getQuery, title)
    if err == sql.ErrNoRows {
        return Task{}, ErrTaskNotFound
    }
    if err != nil {
        return Task{}, err
    }

    task.Complete()

    updateQuery := `UPDATE tasks SET completed = ?, completed_at = ? WHERE title = ?`
    _, err = tx.Exec(updateQuery, task.Completed, task.CompletedAt, title)
    if err != nil {
        return Task{}, err
    }

    if err = tx.Commit(); err != nil {
        return Task{}, err
    }
    
    return task, nil
}

func (r *TaskRepository) UncompleteTask(title string) (Task, error) {
    tx, err := r.db.Beginx()
    if err != nil {
        return Task{}, err
    }
    defer tx.Rollback()
    
    var task Task
    getQuery := `SELECT title, description, completed, created_at, completed_at FROM tasks WHERE title = ?`
    err = tx.Get(&task, getQuery, title)
    if err == sql.ErrNoRows {
        return Task{}, ErrTaskNotFound
    }
    if err != nil {
        return Task{}, err
    }

    task.Uncomplete()

    updateQuery := `UPDATE tasks SET completed = ?, completed_at = ? WHERE title = ?`
    _, err = tx.Exec(updateQuery, task.Completed, task.CompletedAt, title)
    if err != nil {
        return Task{}, err
    }

    if err = tx.Commit(); err != nil {
        return Task{}, err
    }
    
    return task, nil
}

// DeleteTask удаляет задачу
func (r *TaskRepository) DeleteTask(title string) error {
    query := `DELETE FROM tasks WHERE title = ?`
    result, err := r.db.Exec(query, title)
    if err != nil {
        return err
    }
    
    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }
    
    if rows == 0 {
        return ErrTaskNotFound
    }
    
    return nil
}