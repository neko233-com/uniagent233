package agent

import (
	"context"
	"fmt"
	"time"
)

type LoopState struct {
	AgentID    int         `json:"agent_id"`
	TaskID     int         `json:"task_id"`
	Step       int         `json:"step"`
	Status     string      `json:"status"`
	LastAction string      `json:"last_action"`
	Result     interface{} `json:"result"`
}

type AgentLoop struct {
	agent    *Agent
	manager  *Manager
	actorSys *ActorSystem
	state    LoopState
}

func NewAgentLoop(agent *Agent, manager *Manager, actorSys *ActorSystem) *AgentLoop {
	return &AgentLoop{
		agent:    agent,
		manager:  manager,
		actorSys: actorSys,
		state: LoopState{
			AgentID: agent.ID,
			Status:  "idle",
		},
	}
}

func (al *AgentLoop) Run(ctx context.Context, taskID int) error {
	al.state.TaskID = taskID
	al.state.Status = "running"
	al.state.Step = 0

	if err := al.manager.UpdateStatus(al.agent.ID, StatusBusy); err != nil {
		return fmt.Errorf("failed to update agent status: %w", err)
	}

	defer func() {
		al.manager.UpdateStatus(al.agent.ID, StatusIdle)
	}()

	for {
		select {
		case <-ctx.Done():
			al.state.Status = "cancelled"
			return ctx.Err()
		default:
			if err := al.executeStep(); err != nil {
				al.state.Status = "error"
				return err
			}

			if al.isTaskComplete() {
				al.state.Status = "completed"
				return nil
			}

			al.state.Step++
		}
	}
}

func (al *AgentLoop) executeStep() error {
	observation := al.observe()
	plan := al.think(observation)
	result := al.act(plan)
	al.feedback(result)

	return nil
}

func (al *AgentLoop) observe() map[string]interface{} {
	return map[string]interface{}{
		"agent_id": al.agent.ID,
		"task_id":  al.state.TaskID,
		"step":     al.state.Step,
		"status":   al.state.Status,
		"time":     time.Now(),
	}
}

func (al *AgentLoop) think(observation map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"action": "process_task",
		"params": observation,
	}
}

func (al *AgentLoop) act(plan map[string]interface{}) interface{} {
	al.state.LastAction = fmt.Sprintf("Executed action at step %d", al.state.Step)
	return map[string]interface{}{
		"success": true,
		"step":    al.state.Step,
	}
}

func (al *AgentLoop) feedback(result interface{}) {
	al.state.Result = result

	msg := Message{
		Type:    "status_update",
		From:    al.agent.ID,
		To:      0,
		Payload: al.state,
	}
	al.actorSys.SendMessage(msg)
}

func (al *AgentLoop) isTaskComplete() bool {
	return al.state.Step >= 10
}

func (al *AgentLoop) GetState() LoopState {
	return al.state
}
