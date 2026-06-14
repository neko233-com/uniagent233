package agent

import (
	"database/sql"
	"fmt"
	"sync"
	"time"
)

type AgentStatus string

const (
	StatusIdle    AgentStatus = "idle"
	StatusBusy    AgentStatus = "busy"
	StatusError   AgentStatus = "error"
	StatusStopped AgentStatus = "stopped"
)

type Agent struct {
	ID        int         `json:"id"`
	Name      string      `json:"name"`
	Type      string      `json:"type"`
	Status    AgentStatus `json:"status"`
	ModelID   int         `json:"model_id"`
	CreatedAt time.Time   `json:"created_at"`
}

type Manager struct {
	db     *sql.DB
	agents map[int]*Agent
	mu     sync.RWMutex
}

func NewManager(db *sql.DB) *Manager {
	return &Manager{
		db:     db,
		agents: make(map[int]*Agent),
	}
}

func (m *Manager) LoadAgents() error {
	rows, err := m.db.Query("SELECT id, name, type, status, model_id, created_at FROM agents")
	if err != nil {
		return fmt.Errorf("failed to load agents: %w", err)
	}
	defer rows.Close()

	m.mu.Lock()
	defer m.mu.Unlock()

	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Status, &a.ModelID, &a.CreatedAt); err != nil {
			return fmt.Errorf("failed to scan agent: %w", err)
		}
		m.agents[a.ID] = &a
	}

	return nil
}

func (m *Manager) CreateAgent(name, agentType string, modelID int) (*Agent, error) {
	result, err := m.db.Exec(
		"INSERT INTO agents (name, type, status, model_id) VALUES (?, ?, ?, ?)",
		name, agentType, StatusIdle, modelID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	id, _ := result.LastInsertId()
	agent := &Agent{
		ID:      int(id),
		Name:    name,
		Type:    agentType,
		Status:  StatusIdle,
		ModelID: modelID,
	}

	m.mu.Lock()
	m.agents[agent.ID] = agent
	m.mu.Unlock()

	return agent, nil
}

func (m *Manager) GetAgent(id int) (*Agent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	agent, ok := m.agents[id]
	if !ok {
		return nil, fmt.Errorf("agent not found: %d", id)
	}

	return agent, nil
}

func (m *Manager) UpdateStatus(id int, status AgentStatus) error {
	m.mu.Lock()
	agent, ok := m.agents[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("agent not found: %d", id)
	}
	agent.Status = status
	m.mu.Unlock()

	_, err := m.db.Exec("UPDATE agents SET status = ? WHERE id = ?", status, id)
	if err != nil {
		return fmt.Errorf("failed to update agent status: %w", err)
	}

	return nil
}

func (m *Manager) GetIdleWorkers() []*Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var workers []*Agent
	for _, agent := range m.agents {
		if agent.Type == "worker" && agent.Status == StatusIdle {
			workers = append(workers, agent)
		}
	}

	return workers
}

func (m *Manager) GetAllAgents() []*Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	agents := make([]*Agent, 0, len(m.agents))
	for _, agent := range m.agents {
		agents = append(agents, agent)
	}

	return agents
}
