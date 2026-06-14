package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/neko233/uniagent233/internal/agent"
	"github.com/neko233/uniagent233/internal/api"
	"github.com/neko233/uniagent233/internal/database"
	"github.com/neko233/uniagent233/internal/model"
	"github.com/neko233/uniagent233/internal/task"
	"github.com/neko233/uniagent233/internal/websocket"
)

func main() {
	db, err := database.InitSQLite("hermes.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	agentManager := agent.NewManager(db.Conn())
	if err := agentManager.LoadAgents(); err != nil {
		log.Printf("Warning: Failed to load agents: %v", err)
	}

	actorSystem := agent.NewActorSystem()

	modelGateway := model.NewGateway()

	scheduler := task.NewScheduler(db.Conn(), agentManager, actorSystem)
	scheduler.Start()

	wsHub := websocket.NewHub()
	go wsHub.Run()

	router := api.NewRouter(db)

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	fmt.Printf("Hermes Web Backend starting on %s\n", addr)
	fmt.Printf("Agent Manager: %d agents loaded\n", len(agentManager.GetAllAgents()))
	fmt.Printf("Model Gateway: %d providers registered\n", len(modelGateway.ListProviders()))

	go func() {
		if err := http.ListenAndServe(addr, router); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")
	actorSystem.StopAll()
}
