package scheduler

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sd09-scheduler/internal/store"
	"sd09-scheduler/internal/task"
)

func TestRunDueTasksExecutesDueTaskAndRecordsHistory(t *testing.T) {
	dir := t.TempDir()
	historyPath := filepath.Join(dir, "history.json")
	now := time.Now()
	tasks := []task.Task{
		{
			ID:                   "task-1",
			Name:                 "hello",
			Command:              "Write-Output hello",
			Schedule:             "@every 10s",
			Enabled:              true,
			MaxRetries:           0,
			RetryIntervalSeconds: 0,
			NextRunAt:            now.Add(-time.Second),
		},
	}

	runner := Runner{
		TasksPath:   filepath.Join(dir, "tasks.json"),
		HistoryPath: historyPath,
	}

	changed, err := runner.RunDueTasks(context.Background(), tasks, now)
	if err != nil {
		t.Fatalf("run due tasks: %v", err)
	}

	if !changed {
		t.Fatal("expected due task to change next run time")
	}

	if !tasks[0].NextRunAt.After(now) {
		t.Fatalf("expected next run time after now, got %v", tasks[0].NextRunAt)
	}

	history, err := store.LoadHistory(historyPath)
	if err != nil {
		t.Fatalf("load history: %v", err)
	}

	if len(history) != 1 {
		t.Fatalf("expected one history record, got %d", len(history))
	}

	if history[0].Status != task.ExecutionStatusSuccess {
		t.Fatalf("expected success history, got %q", history[0].Status)
	}
}

func TestRunDueTasksSkipsDisabledTask(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	tasks := []task.Task{
		{
			ID:        "task-1",
			Name:      "disabled",
			Command:   "Write-Output hello",
			Schedule:  "@every 10s",
			Enabled:   false,
			NextRunAt: now.Add(-time.Second),
		},
	}

	runner := Runner{
		TasksPath:   filepath.Join(dir, "tasks.json"),
		HistoryPath: filepath.Join(dir, "history.json"),
	}

	changed, err := runner.RunDueTasks(context.Background(), tasks, now)
	if err != nil {
		t.Fatalf("run due tasks: %v", err)
	}

	if changed {
		t.Fatal("expected disabled task to be skipped")
	}

	history, err := store.LoadHistory(runner.HistoryPath)
	if err != nil {
		t.Fatalf("load history: %v", err)
	}

	if len(history) != 0 {
		t.Fatalf("expected no history records, got %d", len(history))
	}
}
