package task

import (
	"errors"
	"strings"
	"time"
)

type TaskStatus string

const (
	TaskStatusEnabled  TaskStatus = "enabled"
	TaskStatusDisabled TaskStatus = "disabled"
)

type ExecutionStatus string

const (
	ExecutionStatusSuccess ExecutionStatus = "success"
	ExecutionStatusFailed  ExecutionStatus = "failed"
)

type Task struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Command              string    `json:"command"`
	Schedule             string    `json:"schedule"`
	Enabled              bool      `json:"enabled"`
	MaxRetries           int       `json:"max_retries"`
	RetryIntervalSeconds int       `json:"retry_interval_seconds"`
	NextRunAt            time.Time `json:"next_run_at"`
}

func (t Task) Status() TaskStatus {
	if t.Enabled {
		return TaskStatusEnabled
	}

	return TaskStatusDisabled
}

func (t Task) Validate() error {
	if strings.TrimSpace(t.Command) == "" {
		return errors.New("task command is required")
	}

	if strings.TrimSpace(t.Schedule) == "" {
		return errors.New("task schedule is required")
	}

	if t.MaxRetries < 0 {
		return errors.New("task max retries cannot be negative")
	}

	if t.RetryIntervalSeconds < 0 {
		return errors.New("task retry interval seconds cannot be negative")
	}

	return nil
}
