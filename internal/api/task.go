package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Task struct {
	ID              int    `json:"id"`
	ProjectID       int    `json:"project_id"`
	ParentTaskID    *int   `json:"parent_task_id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	Status          string `json:"status"`
	Priority        int    `json:"priority"`
	AssignedAgentID *int   `json:"assigned_agent_id"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func (r *Router) listTasks(w http.ResponseWriter, req *http.Request) {
	rows, err := r.db.Conn().Query("SELECT id, project_id, parent_task_id, title, description, status, priority, assigned_agent_id, created_at, updated_at FROM tasks ORDER BY updated_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.ParentTaskID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.AssignedAgentID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (r *Router) createTask(w http.ResponseWriter, req *http.Request) {
	var t Task
	if err := json.NewDecoder(req.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if t.Status == "" {
		t.Status = "pending"
	}

	result, err := r.db.Conn().Exec("INSERT INTO tasks (project_id, parent_task_id, title, description, status, priority, assigned_agent_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		t.ProjectID, t.ParentTaskID, t.Title, t.Description, t.Status, t.Priority, t.AssignedAgentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	t.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func (r *Router) getTask(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var t Task
	err = r.db.Conn().QueryRow("SELECT id, project_id, parent_task_id, title, description, status, priority, assigned_agent_id, created_at, updated_at FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.ProjectID, &t.ParentTaskID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.AssignedAgentID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func (r *Router) updateTask(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var t Task
	if err := json.NewDecoder(req.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = r.db.Conn().Exec("UPDATE tasks SET project_id = ?, parent_task_id = ?, title = ?, description = ?, status = ?, priority = ?, assigned_agent_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		t.ProjectID, t.ParentTaskID, t.Title, t.Description, t.Status, t.Priority, t.AssignedAgentID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	t.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func (r *Router) deleteTask(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	_, err = r.db.Conn().Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
