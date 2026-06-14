package task

import (
	"container/heap"
	"sync"
)

type Task struct {
	ID          int    `json:"id"`
	ProjectID   int    `json:"project_id"`
	ParentID    int    `json:"parent_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    int    `json:"priority"`
	AssignedTo  int    `json:"assigned_to"`
}

type PriorityQueue []*Task

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Priority > pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Task))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

type TaskQueue struct {
	queue PriorityQueue
	mu    sync.Mutex
}

func NewTaskQueue() *TaskQueue {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	return &TaskQueue{
		queue: pq,
	}
}

func (tq *TaskQueue) Push(task *Task) {
	tq.mu.Lock()
	defer tq.mu.Unlock()
	heap.Push(&tq.queue, task)
}

func (tq *TaskQueue) Pop() *Task {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	if tq.queue.Len() == 0 {
		return nil
	}

	return heap.Pop(&tq.queue).(*Task)
}

func (tq *TaskQueue) Len() int {
	tq.mu.Lock()
	defer tq.mu.Unlock()
	return tq.queue.Len()
}
