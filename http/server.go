package http

import (
    "errors"
    "net/http"
    
    "github.com/gorilla/mux"
)

type HTTPServer struct {
    httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandler *HTTPHandlers) *HTTPServer {
    return &HTTPServer{
        httpHandlers: httpHandler,
    }
}

func (s *HTTPServer) StartServer() error {
    router := mux.NewRouter()
    
    // POST /tasks - создание задачи
    router.Path("/tasks").Methods("POST").HandlerFunc(s.httpHandlers.HandleCreateTask)
    
    // GET /tasks/{title} - получить задачу по названию
    router.Path("/tasks/{title}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetTask)
    
    // GET /tasks - получить все задачи
    router.Path("/tasks").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAllTasks)
    
    // GET /tasks/uncompleted - получить невыполненные задачи
    router.Path("/tasks/uncompleted").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAllUncompletedTasks)
    
    // PATCH /tasks/{title} - выполнить/не выполнить задачу
    router.Path("/tasks/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.HandleCompleteTask)
    
    // DELETE /tasks/{title} - удалить задачу
    router.Path("/tasks/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandleDeleteTask)
    
    if err := http.ListenAndServe(":9091", router); err != nil {
        if errors.Is(err, http.ErrServerClosed) {
            return nil
        }
        return err
    }
    
    return nil
}