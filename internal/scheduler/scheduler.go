package scheduler

import (
	"context"
	"fmt"
	"time"

	"sd09-scheduler/internal/executor"
	"sd09-scheduler/internal/schedule"
	"sd09-scheduler/internal/store"
	"sd09-scheduler/internal/task"
)

type Runner struct {
	TasksPath   string
	HistoryPath string
	Tick        time.Duration
}

func (r Runner) Run(ctx context.Context) error {
	if r.Tick <= 0 {
		r.Tick = time.Second
	}

	tasks, err := store.LoadTasks(r.TasksPath)
	if err != nil {
		return fmt.Errorf("load tasks: %w", err)
	}

	now := time.Now()
	if changed, err := initializeNextRunAt(tasks, now); err != nil {
		return err
	} else if changed {
		if err := store.SaveTasks(r.TasksPath, tasks); err != nil {
			return fmt.Errorf("save initialized tasks: %w", err)
		}
	}

	ticker := time.NewTicker(r.Tick)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			changed, err := r.RunDueTasks(ctx, tasks, now)
			if err != nil {
				return err
			}
			if changed {
				if err := store.SaveTasks(r.TasksPath, tasks); err != nil {
					return fmt.Errorf("save tasks: %w", err)
				}
			}
		}
	}
}

func (r Runner) RunDueTasks(ctx context.Context, tasks []task.Task, now time.Time) (bool, error) {
	changed := false

	for i := range tasks {
		current := &tasks[i]
		if !current.Enabled {
			continue
		}

		if current.NextRunAt.IsZero() {
			interval, err := schedule.ParseEvery(current.Schedule)
			if err != nil {
				return changed, fmt.Errorf("parse schedule for task %q: %w", current.ID, err)
			}
			current.NextRunAt = schedule.NextRunAt(now, interval)
			changed = true
			continue
		}

		if current.NextRunAt.After(now) {
			continue
		}

		if err := current.Validate(); err != nil {
			return changed, fmt.Errorf("validate task %q: %w", current.ID, err)
		}

		if err := r.executeWithRetries(ctx, *current); err != nil {
			return changed, err
		}

		interval, err := schedule.ParseEvery(current.Schedule)
		if err != nil {
			return changed, fmt.Errorf("parse schedule for task %q: %w", current.ID, err)
		}
		current.NextRunAt = schedule.NextRunAt(now, interval)
		changed = true
	}

	return changed, nil
}

func (r Runner) executeWithRetries(ctx context.Context, t task.Task) error {
	attempts := t.MaxRetries + 1
	if attempts < 1 {
		attempts = 1
	}

	for attempt := 1; attempt <= attempts; attempt++ {
		result, err := executor.Execute(ctx, t.Command)
		if err != nil {
			return fmt.Errorf("execute task %q: %w", t.ID, err)
		}

		if err := store.AppendHistory(r.HistoryPath, store.NewExecutionRecord(t, attempt, result)); err != nil {
			return fmt.Errorf("append history for task %q: %w", t.ID, err)
		}

		if result.Success() {
			return nil
		}

		if attempt < attempts {
			if err := sleepWithContext(ctx, time.Duration(t.RetryIntervalSeconds)*time.Second); err != nil {
				return err
			}
		}
	}

	return nil
}

func initializeNextRunAt(tasks []task.Task, now time.Time) (bool, error) {
	changed := false
	for i := range tasks {
		if !tasks[i].Enabled || !tasks[i].NextRunAt.IsZero() {
			continue
		}

		interval, err := schedule.ParseEvery(tasks[i].Schedule)
		if err != nil {
			return changed, fmt.Errorf("parse schedule for task %q: %w", tasks[i].ID, err)
		}
		tasks[i].NextRunAt = schedule.NextRunAt(now, interval)
		changed = true
	}

	return changed, nil
}

func sleepWithContext(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
