// Package scheduler provides a fluent task scheduling API built on top of CronService.
//
// Usage:
//
//	func (s *CleanupService) Register(sched *scheduler.SchedulerService) {
//	    sched.Every(5 * time.Minute).Named("cache-purge").Do(s.PurgeExpiredCache)
//	    sched.Cron("0 0 * * *").Named("daily-report").Do(s.GenerateReport)
//	    sched.Start()
//	}
package scheduler

import (
	"fmt"
	"time"

	"github.com/nexgou/server/src/logger"
	"github.com/nexgou/server/src/module/cron"
)

// TaskBuilder is a fluent builder for scheduling a single task.
type TaskBuilder struct {
	sched *SchedulerService
	name  string
	expr  string
}

// Named sets a human-readable name for the task. Must be unique.
func (b *TaskBuilder) Named(name string) *TaskBuilder {
	b.name = name
	return b
}

// Do registers the task function and schedules it.
// Returns an error if the expression or name is invalid.
func (b *TaskBuilder) Do(fn func()) error {
	name := b.name
	if name == "" {
		name = fmt.Sprintf("task_%d", time.Now().UnixNano())
	}
	return b.sched.cronSvc.AddJob(name, b.expr, fn)
}

// SchedulerService wraps CronService with a fluent scheduling API.
type SchedulerService struct {
	cronSvc *cron.CronService
	log     *logger.ScopedLogger
}

// NewSchedulerService creates a new SchedulerService.
// Depends on *cron.CronService and *logger.LoggerService.
func NewSchedulerService(cronSvc *cron.CronService, log *logger.LoggerService) *SchedulerService {
	return &SchedulerService{
		cronSvc: cronSvc,
		log:     log.WithContext("SchedulerService"),
	}
}

// Every returns a builder that schedules the task to run at the given interval.
//
//	sched.Every(30 * time.Second).Named("heartbeat").Do(fn)
func (s *SchedulerService) Every(d time.Duration) *TaskBuilder {
	return &TaskBuilder{
		sched: s,
		expr:  fmt.Sprintf("@every %s", d.String()),
	}
}

// Cron returns a builder for a full cron expression.
//
//	sched.Cron("0 9 * * 1-5").Named("weekday-briefing").Do(fn)
func (s *SchedulerService) Cron(expr string) *TaskBuilder {
	return &TaskBuilder{sched: s, expr: expr}
}

// Hourly returns a builder that runs the task once per hour.
func (s *SchedulerService) Hourly() *TaskBuilder {
	return &TaskBuilder{sched: s, expr: "@hourly"}
}

// Daily returns a builder that runs the task once per day at midnight.
func (s *SchedulerService) Daily() *TaskBuilder {
	return &TaskBuilder{sched: s, expr: "@daily"}
}

// Weekly returns a builder that runs the task once per week.
func (s *SchedulerService) Weekly() *TaskBuilder {
	return &TaskBuilder{sched: s, expr: "@weekly"}
}

// Monthly returns a builder that runs the task once per month.
func (s *SchedulerService) Monthly() *TaskBuilder {
	return &TaskBuilder{sched: s, expr: "@monthly"}
}

// Remove cancels the named task.
func (s *SchedulerService) Remove(name string) {
	s.cronSvc.RemoveJob(name)
}

// Start begins executing scheduled tasks. Safe to call multiple times.
func (s *SchedulerService) Start() {
	s.cronSvc.Start()
}

// Stop halts task execution. Running tasks are allowed to complete.
func (s *SchedulerService) Stop() {
	s.cronSvc.Stop()
}
