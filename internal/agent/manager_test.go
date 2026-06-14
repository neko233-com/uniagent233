package agent

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE agents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		status TEXT DEFAULT 'idle',
		model_id INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	return db
}

func TestCreateAgent(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	manager := NewManager(db)

	agent, err := manager.CreateAgent("Test Agent", "worker", 1)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	if agent.Name != "Test Agent" {
		t.Errorf("Agent name mismatch: got %v want %v", agent.Name, "Test Agent")
	}

	if agent.Type != "worker" {
		t.Errorf("Agent type mismatch: got %v want %v", agent.Type, "worker")
	}

	if agent.Status != StatusIdle {
		t.Errorf("Agent status mismatch: got %v want %v", agent.Status, StatusIdle)
	}
}

func TestGetIdleWorkers(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	manager := NewManager(db)

	manager.CreateAgent("Worker 1", "worker", 1)
	manager.CreateAgent("Worker 2", "worker", 1)
	manager.CreateAgent("Leader 1", "leader", 1)

	workers := manager.GetIdleWorkers()
	if len(workers) != 2 {
		t.Errorf("Expected 2 idle workers, got %d", len(workers))
	}
}
