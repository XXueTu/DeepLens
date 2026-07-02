package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/", s.HelloWorldHandler)
	r.Get("/health", s.healthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		// Agents
		r.Route("/agents", func(r chi.Router) {
			r.Get("/", s.listAgentsHandler)
			r.Post("/", s.createAgentHandler)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", s.getAgentHandler)
				r.Put("/", s.updateAgentHandler)
				r.Delete("/", s.deleteAgentHandler)
				r.Post("/chat", s.chatHandler)
			})
		})

		// Sessions
		r.Route("/sessions", func(r chi.Router) {
			r.Get("/", s.listSessionsHandler)
			r.Post("/", s.createSessionHandler)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", s.getSessionHandler)
				r.Delete("/", s.deleteSessionHandler)
			})
		})
		// Admin: Skills
		r.Route("/skills", func(r chi.Router) {
			r.Get("/", s.listSkillsHandler)
			r.Post("/", s.createSkillHandler)
			r.Delete("/{id}", s.deleteSkillHandler)
		})

		// Admin: Datasets
		r.Route("/datasets", func(r chi.Router) {
			r.Get("/", s.listDatasetsHandler)
			r.Post("/", s.createDatasetHandler)
			r.Delete("/{id}", s.deleteDatasetHandler)
		})

		// Admin: Model Keys
		r.Route("/model-keys", func(r chi.Router) {
			r.Get("/", s.listModelKeysHandler)
			r.Post("/", s.createModelKeyHandler)
			r.Delete("/{id}", s.deleteModelKeyHandler)
		})

		// Admin: MCP Servers
		r.Route("/mcp-servers", func(r chi.Router) {
			r.Get("/", s.listMCPServersHandler)
			r.Post("/", s.createMCPServerHandler)
			r.Delete("/{id}", s.deleteMCPServerHandler)
		})

		// Admin: Cron Jobs
		r.Route("/cron-jobs", func(r chi.Router) {
			r.Get("/", s.listCronJobsHandler)
			r.Post("/", s.createCronJobHandler)
			r.Delete("/{id}", s.deleteCronJobHandler)
		})

		// MCP tool discovery
		r.Get("/mcp-tools", s.listMCPToolsHandler)
	})

	return r
}

func (s *Server) HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	jsonResp, err := json.Marshal(resp)
	if err != nil {
		log.Fatalf("error handling JSON marshal. Err: %v", err)
	}

	_, _ = w.Write(jsonResp)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	stats := s.db.Health()

	for k, v := range s.redisService.Health() {
		stats[k] = v
	}

	jsonResp, _ := json.Marshal(stats)
	_, _ = w.Write(jsonResp)
}
