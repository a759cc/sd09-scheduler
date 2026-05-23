package store

import (
	"path/filepath"
	"testing"
	"time"

	"sd09-scheduler/internal/executor"
	"sd09-scheduler/internal/task"
)

func TestLoadTasksReturnsEmptyWhenFileMissing(t *testing.T) {
	tasks, err := LoadTasks(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("expected missing file to load as empty list, got: %v", err)
	}

	if len(tasks) != 0 {
		t.Fatalf("expected empty tasks, got %d", len(tasks))
	}
}

func TestSaveAndLoadTasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	tasks := []task.Task{
		{
			ID:                   "task-1",
			Name:                 "hello",
			Command:              "echo hello",
			Schedule:             "@every 10s",
			Enabled:              true,
			MaxRetries:           1,
			RetryIntervalSeconds: 1,
		},
	}

	if err := SaveTasks(path, tasks); err != nil {
		t.Fatalf("save tasks: %v", err)
	}

	got, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("load tasks: %v", err)
	}

	if len(got) != 1 || got[0].ID != "task-1" {
		t.Fatalf("unexpected tasks: %#v", got)
	}
}

func TestAppendHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	sampleTask := task.Task{ID: "task-1", Name: "hello"}
	result := executor.Result{
		Command:    "echo hello",
		Stdout:     "hello\n",
		ExitCode:   0,
		StartedAt:  time.Now(),
		FinishedAt: time.Now(),
	}

	if err := AppendHistory(path, NewExecutionRecord(sampleTask, 1, result)); err != nil {
		t.Fatalf("append history: %v", err)
	}

	history, err := LoadHistory(path)
	if err != nil {
		t.Fatalf("load history: %v", err)
	}

	if len(history) != 1 {
		t.Fatalf("expected one history record, got %d", len(history))
	}

	if history[0].Status != task.ExecutionStatusSuccess {
		t.Fatalf("expected success status, got %q", history[0].Status)
	}
}
