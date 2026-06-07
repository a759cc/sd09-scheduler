package store

import (
	"errors"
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

func TestAddTask(t *testing.T) {
	tasks, err := AddTask(nil, task.Task{
		ID:                   "task-1",
		Command:              "echo hello",
		Schedule:             "@every 10s",
		Enabled:              true,
		RetryIntervalSeconds: 1,
	})
	if err != nil {
		t.Fatalf("add task: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(tasks))
	}

	if tasks[0].Name != "task-1" {
		t.Fatalf("expected blank name to default to id, got %q", tasks[0].Name)
	}
}

func TestAddTaskRejectsDuplicateID(t *testing.T) {
	existing := []task.Task{
		{ID: "task-1", Command: "echo old", Schedule: "@every 10s"},
	}

	_, err := AddTask(existing, task.Task{
		ID:       "task-1",
		Command:  "echo new",
		Schedule: "@every 10s",
	})
	if !errors.Is(err, ErrTaskExists) {
		t.Fatalf("expected duplicate task error, got: %v", err)
	}
}

func TestDeleteTask(t *testing.T) {
	tasks := []task.Task{
		{ID: "task-1", Command: "echo one", Schedule: "@every 10s"},
		{ID: "task-2", Command: "echo two", Schedule: "@every 10s"},
	}

	got, err := DeleteTask(tasks, "task-1")
	if err != nil {
		t.Fatalf("delete task: %v", err)
	}

	if len(got) != 1 || got[0].ID != "task-2" {
		t.Fatalf("unexpected tasks after delete: %#v", got)
	}
}

func TestDeleteTaskRejectsMissingID(t *testing.T) {
	_, err := DeleteTask(nil, "missing")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected task not found error, got: %v", err)
	}
}

func TestSetTaskEnabled(t *testing.T) {
	tasks := []task.Task{
		{ID: "task-1", Command: "echo hello", Schedule: "@every 10s", Enabled: false},
	}

	got, err := SetTaskEnabled(tasks, "task-1", true)
	if err != nil {
		t.Fatalf("enable task: %v", err)
	}

	if !got[0].Enabled {
		t.Fatal("expected task to be enabled")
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
