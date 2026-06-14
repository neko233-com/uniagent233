package agent

import (
	"fmt"
	"sync"
)

type Message struct {
	Type    string      `json:"type"`
	From    int         `json:"from"`
	To      int         `json:"to"`
	Payload interface{} `json:"payload"`
}

type Actor struct {
	ID       int
	Inbox    chan Message
	Handlers map[string]func(Message)
	mu       sync.RWMutex
}

func NewActor(id int) *Actor {
	return &Actor{
		ID:       id,
		Inbox:    make(chan Message, 100),
		Handlers: make(map[string]func(Message)),
	}
}

func (a *Actor) RegisterHandler(msgType string, handler func(Message)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Handlers[msgType] = handler
}

func (a *Actor) Start() {
	go func() {
		for msg := range a.Inbox {
			a.mu.RLock()
			handler, ok := a.Handlers[msg.Type]
			a.mu.RUnlock()

			if ok {
				handler(msg)
			} else {
				fmt.Printf("No handler for message type: %s\n", msg.Type)
			}
		}
	}()
}

func (a *Actor) Stop() {
	close(a.Inbox)
}

type ActorSystem struct {
	actors map[int]*Actor
	mu     sync.RWMutex
}

func NewActorSystem() *ActorSystem {
	return &ActorSystem{
		actors: make(map[int]*Actor),
	}
}

func (as *ActorSystem) CreateActor(id int) *Actor {
	as.mu.Lock()
	defer as.mu.Unlock()

	actor := NewActor(id)
	as.actors[id] = actor
	actor.Start()

	return actor
}

func (as *ActorSystem) GetActor(id int) (*Actor, error) {
	as.mu.RLock()
	defer as.mu.RUnlock()

	actor, ok := as.actors[id]
	if !ok {
		return nil, fmt.Errorf("actor not found: %d", id)
	}

	return actor, nil
}

func (as *ActorSystem) SendMessage(msg Message) error {
	as.mu.RLock()
	actor, ok := as.actors[msg.To]
	as.mu.RUnlock()

	if !ok {
		return fmt.Errorf("target actor not found: %d", msg.To)
	}

	actor.Inbox <- msg
	return nil
}

func (as *ActorSystem) StopAll() {
	as.mu.Lock()
	defer as.mu.Unlock()

	for _, actor := range as.actors {
		actor.Stop()
	}
}
