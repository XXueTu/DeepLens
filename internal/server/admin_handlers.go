package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// --- Generic helpers ---

func (s *Server) adminDB() *sql.DB {
	return s.db.DB()
}

func adminList(db *sql.DB, w http.ResponseWriter, r *http.Request, table string) {
	rows, err := db.QueryContext(r.Context(), fmt.Sprintf("SELECT id, name, config, created_at FROM %s ORDER BY created_at DESC", table))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var items []map[string]any
	for rows.Next() {
		var id, name string
		var config []byte
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &name, &config, &createdAt); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		var cfg any
		_ = json.Unmarshal(config, &cfg)
		items = append(items, map[string]any{
			"id":         id,
			"name":       name,
			"config":     cfg,
			"created_at": createdAt.Time,
		})
	}
	respondJSON(w, http.StatusOK, map[string]any{table: items})
}

func adminCreate(db *sql.DB, w http.ResponseWriter, r *http.Request, table string, fields []string) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, _ := body["name"].(string)
	config, _ := json.Marshal(body["config"])
	id := uuid.New().String()

	_, err := db.ExecContext(r.Context(),
		fmt.Sprintf("INSERT INTO %s (id, name, config) VALUES ($1, $2, $3)", table),
		id, name, config)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, map[string]any{"id": id, "name": name})
}

func adminDelete(db *sql.DB, w http.ResponseWriter, r *http.Request, table string) {
	id := chi.URLParam(r, "id")
	_, err := db.ExecContext(r.Context(), fmt.Sprintf("DELETE FROM %s WHERE id = $1", table), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- Skills ---

func (s *Server) listSkillsHandler(w http.ResponseWriter, r *http.Request) {
	adminList(s.adminDB(), w, r, "skills")
}

func (s *Server) createSkillHandler(w http.ResponseWriter, r *http.Request) {
	adminCreate(s.adminDB(), w, r, "skills", []string{"name", "config"})
}

func (s *Server) deleteSkillHandler(w http.ResponseWriter, r *http.Request) {
	adminDelete(s.adminDB(), w, r, "skills")
}

// --- Datasets ---

func (s *Server) listDatasetsHandler(w http.ResponseWriter, r *http.Request) {
	adminList(s.adminDB(), w, r, "datasets")
}

func (s *Server) createDatasetHandler(w http.ResponseWriter, r *http.Request) {
	adminCreate(s.adminDB(), w, r, "datasets", []string{"name", "config"})
}

func (s *Server) deleteDatasetHandler(w http.ResponseWriter, r *http.Request) {
	adminDelete(s.adminDB(), w, r, "datasets")
}

// --- Model Keys ---

func (s *Server) listModelKeysHandler(w http.ResponseWriter, r *http.Request) {
	db := s.adminDB()
	rows, err := db.QueryContext(r.Context(),
		"SELECT id, provider, alias, is_default, rate_limit FROM model_keys ORDER BY created_at DESC")
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var keys []map[string]any
	for rows.Next() {
		var id, provider, alias string
		var isDefault bool
		var rateLimit int
		if err := rows.Scan(&id, &provider, &alias, &isDefault, &rateLimit); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		keys = append(keys, map[string]any{
			"id":          id,
			"provider":    provider,
			"alias":       alias,
			"is_default":  isDefault,
			"rate_limit":  rateLimit,
		})
	}
	respondJSON(w, http.StatusOK, map[string]any{"keys": keys})
}

func (s *Server) createModelKeyHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider string `json:"provider"`
		Alias    string `json:"alias"`
		Key      string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	id := uuid.New().String()
	_, err := s.adminDB().ExecContext(r.Context(),
		"INSERT INTO model_keys (id, provider, alias, encrypted_key) VALUES ($1, $2, $3, $4)",
		id, body.Provider, body.Alias, body.Key)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) deleteModelKeyHandler(w http.ResponseWriter, r *http.Request) {
	adminDelete(s.adminDB(), w, r, "model_keys")
}

// --- MCP Servers ---

func (s *Server) listMCPServersHandler(w http.ResponseWriter, r *http.Request) {
	adminList(s.adminDB(), w, r, "mcp_servers")
}

func (s *Server) createMCPServerHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string            `json:"name"`
		Transport string            `json:"transport"`
		Command   string            `json:"command"`
		Endpoint  string            `json:"endpoint"`
		Env       map[string]string `json:"env"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	envJSON, _ := json.Marshal(body.Env)
	id := uuid.New().String()
	_, err := s.adminDB().ExecContext(r.Context(),
		`INSERT INTO mcp_servers (id, name, transport, command, endpoint, env) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, body.Name, body.Transport, body.Command, body.Endpoint, envJSON)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if s.mcpManager != nil {
		_ = s.mcpManager.OnCreated(r.Context(), id)
	}

	respondJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) deleteMCPServerHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if s.mcpManager != nil {
		_ = s.mcpManager.OnDeleted(r.Context(), id)
	}
	_, err := s.adminDB().ExecContext(r.Context(), `DELETE FROM mcp_servers WHERE id = $1`, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- Cron Jobs ---

func (s *Server) listCronJobsHandler(w http.ResponseWriter, r *http.Request) {
	db := s.adminDB()
	rows, err := db.QueryContext(r.Context(),
		"SELECT id, agent_id, schedule, enabled FROM cron_jobs ORDER BY created_at DESC")
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var jobs []map[string]any
	for rows.Next() {
		var id, agentID, schedule string
		var enabled bool
		if err := rows.Scan(&id, &agentID, &schedule, &enabled); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		jobs = append(jobs, map[string]any{
			"id":       id,
			"agent_id": agentID,
			"schedule": schedule,
			"enabled":  enabled,
		})
	}
	respondJSON(w, http.StatusOK, map[string]any{"jobs": jobs})
}

func (s *Server) createCronJobHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AgentID  string `json:"agent_id"`
		Schedule string `json:"schedule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	id := uuid.New().String()
	_, err := s.adminDB().ExecContext(r.Context(),
		"INSERT INTO cron_jobs (id, agent_id, schedule) VALUES ($1, $2, $3)",
		id, body.AgentID, body.Schedule)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) deleteCronJobHandler(w http.ResponseWriter, r *http.Request) {
	adminDelete(s.adminDB(), w, r, "cron_jobs")
}

// listMCPToolsHandler returns all tools discovered from connected MCP servers.
func (s *Server) listMCPToolsHandler(w http.ResponseWriter, r *http.Request) {
	if s.mcpManager == nil {
		respondJSON(w, http.StatusOK, map[string]any{"tools": []any{}})
		return
	}
	tools := s.mcpManager.Runtime().ListTools()
	var out []map[string]any
	for _, t := range tools {
		out = append(out, map[string]any{
			"name":        t.Name(),
			"description": t.Description(),
			"schema":      t.Schema(),
		})
	}
	respondJSON(w, http.StatusOK, map[string]any{"tools": out})
}
