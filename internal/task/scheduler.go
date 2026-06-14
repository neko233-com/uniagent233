package task

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/neko233/uniagent233/internal/agent"
)

type Scheduler struct {
	db       *sql.DB
	manager  *agent.Manager
	actorSys *agent.ActorSystem
	queue    *TaskQueue
	running  map[int]context.CancelFunc
	mu       sync.RWMutex
}

func NewScheduler(db *sql.DB, manager *agent.Manager, actorSys *agent.ActorSystem) *Scheduler {
	return &Scheduler{
		db:       db,
		manager:  manager,
		actorSys: actorSys,
		queue:    NewTaskQueue(),
		running:  make(map[int]context.CancelFunc),
	}
}

func (s *Scheduler) Start() {
	go s.processLoop()
}

func (s *Scheduler) processLoop() {
	for {
		workers := s.manager.GetIdleWorkers()

		if len(workers) > 0 {
			for _, worker := range workers {
				task := s.queue.Pop()
				if task == nil {
					break
				}

				go s.executeTask(worker, task)
			}
		}

		time.Sleep(100 * time.Millisecond)
	}
}

func (s *Scheduler) executeTask(worker *agent.Agent, task *Task) {
	ctx, cancel := context.WithCancel(context.Background())

	s.mu.Lock()
	s.running[task.ID] = cancel
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.running, task.ID)
		s.mu.Unlock()
	}()

	s.updateTaskStatus(task.ID, "running")

	loop := agent.NewAgentLoop(worker, s.manager, s.actorSys)
	if err := loop.Run(ctx, task.ID); err != nil {
		s.updateTaskStatus(task.ID, "failed")
		return
	}

	s.updateTaskStatus(task.ID, "completed")
}

func (s *Scheduler) AddTask(task *Task) error {
	result, err := s.db.Exec(
		"INSERT INTO tasks (project_id, parent_task_id, title, description, status, priority, assigned_agent_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		task.ProjectID, task.ParentID, task.Title, task.Description, "pending", task.Priority, task.AssignedTo,
	)
	if err != nil {
		return fmt.Errorf("failed to insert task: %w", err)
	}

	id, _ := result.LastInsertId()
	task.ID = int(id)
	task.Status = "pending"

	s.queue.Push(task)

	return nil
}

func (s *Scheduler) CancelTask(taskID int) error {
	s.mu.Lock()
	cancel, ok := s.running[taskID]
	s.mu.Unlock()

	if ok {
		cancel()
	}

	s.updateTaskStatus(taskID, "cancelled")
	return nil
}

func (s *Scheduler) updateTaskStatus(taskID int, status string) {
	_, err := s.db.Exec(
		"UPDATE tasks SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		status, taskID,
	)
	if err != nil {
		fmt.Printf("Failed to update task status: %v\n", err)
	}
}

func (s *Scheduler) GetTaskStatus(taskID int) (string, error) {
	var status string
	err := s.db.QueryRow("SELECT status FROM tasks WHERE id = ?", taskID).Scan(&status)
	if err != nil {
		return "", err
	}
	return status, nil
}
