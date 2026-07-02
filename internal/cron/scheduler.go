package cron

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"DeepLens/internal/agent"

	"github.com/google/uuid"
)

// Scheduler loads cron_jobs from the database and executes agents on schedule.
type Scheduler struct {
	db       *sql.DB
	runtime  *agent.AgentRuntime
	stopCh   chan struct{}
	wg       sync.WaitGroup
	location *time.Location
}

// NewScheduler creates a scheduler backed by the given DB and agent runtime.
func NewScheduler(db *sql.DB, runtime *agent.AgentRuntime) *Scheduler {
	return &Scheduler{
		db:       db,
		runtime:  runtime,
		stopCh:   make(chan struct{}),
		location: time.Local,
	}
}

// Start begins the scheduling loop. It reloads jobs every minute.
func (s *Scheduler) Start(ctx context.Context) error {
	if err := s.scheduleAll(ctx); err != nil {
		return fmt.Errorf("initial schedule: %w", err)
	}

	s.wg.Add(1)
	go s.loop(ctx)
	return nil
}

// Stop halts the scheduler and waits for in-flight runs to finish.
func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.wg.Wait()
}

func (s *Scheduler) loop(ctx context.Context) {
	defer s.wg.Done()
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.runDueJobs(ctx); err != nil {
				log.Printf("cron runDueJobs error: %v", err)
			}
			if err := s.scheduleAll(ctx); err != nil {
				log.Printf("cron scheduleAll error: %v", err)
			}
		}
	}
}

// runDueJobs executes any jobs whose next_run is in the past.
func (s *Scheduler) runDueJobs(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, agent_id, payload FROM cron_jobs
		 WHERE enabled = true AND next_run IS NOT NULL AND next_run <= NOW()`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, agentID string
		var payload []byte
		if err := rows.Scan(&id, &agentID, &payload); err != nil {
			return err
		}

		session, err := s.createSession(ctx, agentID)
		if err != nil {
			log.Printf("cron create session for job %s: %v", id, err)
			continue
		}

		go s.executeJob(ctx, id, session.ID, payload)
	}
	return rows.Err()
}

func (s *Scheduler) executeJob(ctx context.Context, jobID, sessionID string, payload []byte) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("cron job %s panicked: %v", jobID, r)
		}
	}()

	message := "Execute scheduled task"
	if len(payload) > 0 {
		message = string(payload)
	}

	_, _ = s.runtime.Run(ctx, agent.RunRequest{
		SessionID: sessionID,
		Message:   message,
	})

	_, _ = s.db.ExecContext(ctx,
		`UPDATE cron_jobs SET last_run = NOW() WHERE id = $1`, jobID)
}

func (s *Scheduler) createSession(ctx context.Context, agentID string) (*agent.Session, error) {
	id := uuid.NewString()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (id, agent_id, user_id, title) VALUES ($1, $2, $3, $4)`,
		id, agentID, "cron", "Cron run")
	if err != nil {
		return nil, err
	}
	return &agent.Session{ID: id, AgentID: agentID, UserID: "cron"}, nil
}

// scheduleAll recalculates next_run for enabled jobs that have no next_run or a next_run in the past.
func (s *Scheduler) scheduleAll(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, schedule FROM cron_jobs WHERE enabled = true`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, schedule string
		if err := rows.Scan(&id, &schedule); err != nil {
			return err
		}

		var nextRun sql.NullTime
		err := s.db.QueryRowContext(ctx,
			`SELECT next_run FROM cron_jobs WHERE id = $1`, id).Scan(&nextRun)
		if err != nil {
			continue
		}

		if !nextRun.Valid || nextRun.Time.Before(time.Now()) {
			next, err := nextRunTime(schedule, s.location)
			if err != nil {
				log.Printf("cron parse schedule for job %s: %v", id, err)
				continue
			}
			_, _ = s.db.ExecContext(ctx,
				`UPDATE cron_jobs SET next_run = $1 WHERE id = $2`, next, id)
		}
	}
	return rows.Err()
}

// nextRunTime parses a simple cron expression and returns the next matching time.
func nextRunTime(schedule string, loc *time.Location) (time.Time, error) {
	parts := strings.Fields(schedule)
	if len(parts) != 5 {
		return time.Time{}, fmt.Errorf("schedule must have 5 fields: %s", schedule)
	}

	now := time.Now().In(loc)
	start := now.Truncate(time.Minute).Add(time.Minute)
	limit := start.Add(366 * 24 * time.Hour)

	for t := start; t.Before(limit); t = t.Add(time.Minute) {
		if matchesField(parts[0], t.Minute()) &&
			matchesField(parts[1], t.Hour()) &&
			matchesField(parts[2], t.Day()) &&
			matchesField(parts[3], int(t.Month())) &&
			matchesDow(parts[4], t.Weekday()) {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("no next run found within one year")
}

func matchesField(expr string, value int) bool {
	if expr == "*" {
		return true
	}
	for _, part := range strings.Split(expr, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			base, step, _ := strings.Cut(part, "/")
			if base != "*" {
				continue
			}
			s, _ := strconv.Atoi(step)
			if s > 0 && value%s == 0 {
				return true
			}
			continue
		}
		if v, err := strconv.Atoi(part); err == nil && v == value {
			return true
		}
	}
	return false
}

func matchesDow(expr string, dow time.Weekday) bool {
	if expr == "*" {
		return true
	}
	value := int(dow)
	// Cron Sunday is 0 in many implementations; Go Sunday is 0 too.
	for _, part := range strings.Split(expr, ",") {
		part = strings.TrimSpace(part)
		if v, err := strconv.Atoi(part); err == nil && v == value {
			return true
		}
	}
	return false
}
