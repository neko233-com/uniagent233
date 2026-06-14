package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Model struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Provider  string `json:"provider"`
	APIKey    string `json:"api_key"`
	Endpoint  string `json:"endpoint"`
	Config    string `json:"config"`
	CreatedAt string `json:"created_at"`
}

func (r *Router) listModels(w http.ResponseWriter, req *http.Request) {
	rows, err := r.db.Conn().Query("SELECT id, name, provider, api_key, endpoint, config, created_at FROM models ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var models []Model
	for rows.Next() {
		var m Model
		if err := rows.Scan(&m.ID, &m.Name, &m.Provider, &m.APIKey, &m.Endpoint, &m.Config, &m.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		models = append(models, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models)
}

func (r *Router) createModel(w http.ResponseWriter, req *http.Request) {
	var m Model
	if err := json.NewDecoder(req.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := r.db.Conn().Exec("INSERT INTO models (name, provider, api_key, endpoint, config) VALUES (?, ?, ?, ?, ?)",
		m.Name, m.Provider, m.APIKey, m.Endpoint, m.Config)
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

func (r *Router) getModel(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid model ID", http.StatusBadRequest)
		return
	}

	var m Model
	err = r.db.Conn().QueryRow("SELECT id, name, provider, api_key, endpoint, config, created_at FROM models WHERE id = ?", id).
		Scan(&m.ID, &m.Name, &m.Provider, &m.APIKey, &m.Endpoint, &m.Config, &m.CreatedAt)
	if err != nil {
		http.Error(w, "Model not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (r *Router) updateModel(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid model ID", http.StatusBadRequest)
		return
	}

	var m Model
	if err := json.NewDecoder(req.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = r.db.Conn().Exec("UPDATE models SET name = ?, provider = ?, api_key = ?, endpoint = ?, config = ? WHERE id = ?",
		m.Name, m.Provider, m.APIKey, m.Endpoint, m.Config, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	m.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (r *Router) deleteModel(w http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid model ID", http.StatusBadRequest)
		return
	}

	_, err = r.db.Conn().Exec("DELETE FROM models WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
