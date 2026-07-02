package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"DeepLens/internal/agent"
	"DeepLens/internal/cron"
	"DeepLens/internal/database"
	"DeepLens/internal/mcp"
	"DeepLens/internal/session"
)

type Server struct {
	port int

	db           database.Service
	redisService database.RedisService

	agentRepo    *agent.AgentRepository
	sessionRepo  *session.Repository
	agentRuntime *agent.AgentRuntime
	scheduler    *cron.Scheduler
	mcpManager   *mcp.Manager
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	dbSvc := database.New()
	db := dbSvc.DB()

	agentRepo := agent.NewAgentRepository(db)
	sessionRepo := session.NewRepository(db)
	agentRuntime := agent.NewAgentRuntime(sessionRepo, agent.NewMockExecutor())
	scheduler := cron.NewScheduler(db, agentRuntime)
	mcpManager := mcp.NewManager(db)

	// Run database migrations on startup.
	if err := dbSvc.RunMigrations("./internal/database/migrations"); err != nil {
		fmt.Fprintf(os.Stderr, "migration error: %v\n", err)
		os.Exit(1)
	}

	// Seed default agent if none exists.
	if err := agent.SeedDefaultAgent(db); err != nil {
		fmt.Fprintf(os.Stderr, "seed error: %v\n", err)
		os.Exit(1)
	}

	// Start cron scheduler.
	if err := scheduler.Start(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "scheduler error: %v\n", err)
		os.Exit(1)
	}

	// Load and connect configured MCP servers.
	if err := mcpManager.LoadAll(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "mcp load error: %v\n", err)
		os.Exit(1)
	}
	go mcpManager.Runtime().StartHealthChecks(context.Background(), 30*time.Second)

	serverImpl := &Server{
		port: port,

		db:           dbSvc,
		redisService: database.NewRedis(),

		agentRepo:    agentRepo,
		sessionRepo:  sessionRepo,
		agentRuntime: agentRuntime,
		scheduler:    scheduler,
		mcpManager:   mcpManager,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", serverImpl.port),
		Handler:      serverImpl.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
