package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Message struct {
	ID        int    `json:"id"`
	TaskID    int    `json:"task_id"`
	AgentID   *int   `json:"agent_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func (r *Router) listMessages(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	taskID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	rows, err := r.db.Conn().Query("SELECT id, task_id, agent_id, role, content, created_at FROM messages WHERE task_id = ? ORDER BY created_at ASC", taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.TaskID, &m.AgentID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		messages = append(messages, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (r *Router) createMessage(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	taskID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var m Message
	if err := json.NewDecoder(req.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m.TaskID = taskID

	result, err := r.db.Conn().Exec("INSERT INTO messages (task_id, agent_id, role, content) VALUES (?, ?, ?, ?)",
		m.TaskID, m.AgentID, m.Role, m.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	m.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}
