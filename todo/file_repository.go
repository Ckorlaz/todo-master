package todo

import (
    "encoding/json"
    "os"
    "sync"
)

type FileRepository struct {
    filename string
    tasks    map[string]Task
    mtx      sync.RWMutex
}

func NewFileRepository(filename string) (*FileRepository, error) {
    repo := &FileRepository{
        filename: filename,
        tasks:    make(map[string]Task),
    }
    
    // Загружаем из файла если существует
    if err := repo.load(); err != nil && !os.IsNotExist(err) {
        return nil, err
    }
    
    return repo, nil
}

func (r *FileRepository) load() error {
    data, err := os.ReadFile(r.filename)
    if err != nil {
        return err
    }
    
    return json.Unmarshal(data, &r.tasks)
}

func (r *FileRepository) save() error {
    data, err := json.MarshalIndent(r.tasks, "", "  ")
    if err != nil {
        return err
    }
    
    return os.WriteFile(r.filename, data, 0644)
}

func (r *FileRepository) AddTask(task Task) error {
    r.mtx.Lock()
    defer r.mtx.Unlock()
    
    if _, ok := r.tasks[task.Title]; ok {
        return ErrTaskAlreadyExists
    }
    
    r.tasks[task.Title] = task
    return r.save()
}

func (r *FileRepository) GetTask(title string) (Task, error) {
    r.mtx.RLock()
    defer r.mtx.RUnlock()
    
    task, ok := r.tasks[title]
    if !ok {
        return Task{}, ErrTaskNotFound
    }
    return task, nil
}

func (r *FileRepository) ListTasks() (map[string]Task, error) {
    r.mtx.RLock()
    defer r.mtx.RUnlock()
    
    result := make(map[string]Task, len(r.tasks))
    for k, v := range r.tasks {
        result[k] = v
    }
    return result, nil
}

func (r *FileRepository) ListUncompletedTasks() (map[string]Task, error) {
    r.mtx.RLock()
    defer r.mtx.RUnlock()
    
    result := make(map[string]Task)
    for k, v := range r.tasks {
        if !v.Completed {
            result[k] = v
        }
    }
    return result, nil
}

func (r *FileRepository) CompleteTask(title string) (Task, error) {
    r.mtx.Lock()
    defer r.mtx.Unlock()
    
    task, ok := r.tasks[title]
    if !ok {
        return Task{}, ErrTaskNotFound
    }
    
    task.Complete()
    r.tasks[title] = task
    
    return task, r.save()
}

func (r *FileRepository) UncompleteTask(title string) (Task, error) {
    r.mtx.Lock()
    defer r.mtx.Unlock()
    
    task, ok := r.tasks[title]
    if !ok {
        return Task{}, ErrTaskNotFound
    }
    
    task.Uncomplete()
    r.tasks[title] = task
    
    return task, r.save()
}

func (r *FileRepository) DeleteTask(title string) error {
    r.mtx.Lock()
    defer r.mtx.Unlock()
    
    if _, ok := r.tasks[title]; !ok {
        return ErrTaskNotFound
    }
    
    delete(r.tasks, title)
    return r.save()
}