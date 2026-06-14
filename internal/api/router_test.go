package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/neko233/uniagent233/internal/database"
)

func TestHealthCheck(t *testing.T) {
	db, err := database.InitSQLite(":memory:")
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	router := NewRouter(db)

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var response map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if response["status"] != "ok" {
		t.Errorf("Handler returned unexpected body: got %v want %v", response["status"], "ok")
	}
}

func TestCreateProject(t *testing.T) {
	db, err := database.InitSQLite(":memory:")
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	router := NewRouter(db)

	body := `{"name": "Test Project", "description": "Test Description"}`
	req, err := http.NewRequest("POST", "/api/projects", io.NopCloser(strings.NewReader(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var project Project
	if err := json.NewDecoder(rr.Body).Decode(&project); err != nil {
		t.Fatal(err)
	}

	if project.Name != "Test Project" {
		t.Errorf("Project name mismatch: got %v want %v", project.Name, "Test Project")
	}

	if project.Description != "Test Description" {
		t.Errorf("Project description mismatch: got %v want %v", project.Description, "Test Description")
	}

	if project.Mode != "yolo" {
		t.Errorf("Project default mode mismatch: got %v want %v", project.Mode, "yolo")
	}
}
