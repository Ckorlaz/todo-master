package todo

type List struct {
    repo interface {
        AddTask(Task) error
        GetTask(string) (Task, error)
        ListTasks() (map[string]Task, error)
        ListUncompletedTasks() (map[string]Task, error)
        CompleteTask(string) (Task, error)
        UncompleteTask(string) (Task, error)
        DeleteTask(string) error
    }
}

func NewListFromRepo(repo interface {
    AddTask(Task) error
    GetTask(string) (Task, error)
    ListTasks() (map[string]Task, error)
    ListUncompletedTasks() (map[string]Task, error)
    CompleteTask(string) (Task, error)
    UncompleteTask(string) (Task, error)
    DeleteTask(string) error
}) *List {
    return &List{repo: repo}
}

func (l *List) AddTask(task Task) error {
    return l.repo.AddTask(task)
}

func (l *List) GetTask(title string) (Task, error) {
    return l.repo.GetTask(title)
}

func (l *List) ListTasks() map[string]Task {
    tasks, err := l.repo.ListTasks()
    if err != nil {
        return make(map[string]Task)
    }
    return tasks
}

func (l *List) ListUncompletedTasks() map[string]Task {
    tasks, err := l.repo.ListUncompletedTasks()
    if err != nil {
        return make(map[string]Task)
    }
    return tasks
}

func (l *List) CompleteTask(title string) (Task, error) {
    return l.repo.CompleteTask(title)
}

func (l *List) UncompleteTask(title string) (Task, error) {
    return l.repo.UncompleteTask(title)
}

func (l *List) DeleteTask(title string) error {
    return l.repo.DeleteTask(title)
}