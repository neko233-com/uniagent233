package api

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/neko233/uniagent233/internal/database"
)

type Router struct {
	db     *database.DB
	router *mux.Router
}

func NewRouter(db *database.DB) *Router {
	r := &Router{
		db:     db,
		router: mux.NewRouter(),
	}
	r.setupRoutes()
	return r
}

func (r *Router) setupRoutes() {
	r.router.HandleFunc("/health", r.healthCheck).Methods("GET")

	api := r.router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/projects", r.listProjects).Methods("GET")
	api.HandleFunc("/projects", r.createProject).Methods("POST")
	api.HandleFunc("/projects/{id}", r.getProject).Methods("GET")
	api.HandleFunc("/projects/{id}", r.updateProject).Methods("PUT")
	api.HandleFunc("/projects/{id}", r.deleteProject).Methods("DELETE")

	api.HandleFunc("/agents", r.listAgents).Methods("GET")
	api.HandleFunc("/agents", r.createAgent).Methods("POST")
	api.HandleFunc("/agents/{id}", r.getAgent).Methods("GET")
	api.HandleFunc("/agents/{id}", r.updateAgent).Methods("PUT")
	api.HandleFunc("/agents/{id}", r.deleteAgent).Methods("DELETE")

	api.HandleFunc("/tasks", r.listTasks).Methods("GET")
	api.HandleFunc("/tasks", r.createTask).Methods("POST")
	api.HandleFunc("/tasks/{id}", r.getTask).Methods("GET")
	api.HandleFunc("/tasks/{id}", r.updateTask).Methods("PUT")
	api.HandleFunc("/tasks/{id}", r.deleteTask).Methods("DELETE")

	api.HandleFunc("/tasks/{id}/messages", r.listMessages).Methods("GET")
	api.HandleFunc("/tasks/{id}/messages", r.createMessage).Methods("POST")

	api.HandleFunc("/models", r.listModels).Methods("GET")
	api.HandleFunc("/models", r.createModel).Methods("POST")
	api.HandleFunc("/models/{id}", r.getModel).Methods("GET")
	api.HandleFunc("/models/{id}", r.updateModel).Methods("PUT")
	api.HandleFunc("/models/{id}", r.deleteModel).Methods("DELETE")

	r.router.HandleFunc("/ws/agent/{id}", r.websocketAgent)
	r.router.HandleFunc("/ws/task/{id}", r.websocketTask)
	r.router.HandleFunc("/ws/animation", r.websocketAnimation)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.router.ServeHTTP(w, req)
}
