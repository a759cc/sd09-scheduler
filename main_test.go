package main

import (
	"path/filepath"
	"testing"

	"sd09-scheduler/internal/store"
)

func TestTaskManagementCommands(t *testing.T) {
	tasksPath := filepath.Join(t.TempDir(), "tasks.json")

	if err := run([]string{
		"add",
		"-tasks", tasksPath,
		"-id", "manual-task",
		"-name", "manual demo",
		"-command", "echo hello",
		"-schedule", "@every 10s",
		"-max-retries", "1",
		"-retry-interval", "2",
	}); err != nil {
		t.Fatalf("add task: %v", err)
	}

	tasks, err := store.LoadTasks(tasksPath)
	if err != nil {
		t.Fatalf("load tasks after add: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != "manual-task" {
		t.Fatalf("unexpected tasks after add: %#v", tasks)
	}
	if !tasks[0].Enabled {
		t.Fatal("expected task to be enabled by default")
	}
	if tasks[0].NextRunAt.IsZero() {
		t.Fatal("expected add command to initialize next run time")
	}

	if err := run([]string{"disable", "-tasks", tasksPath, "-id", "manual-task"}); err != nil {
		t.Fatalf("disable task: %v", err)
	}
	tasks, err = store.LoadTasks(tasksPath)
	if err != nil {
		t.Fatalf("load tasks after disable: %v", err)
	}
	if tasks[0].Enabled {
		t.Fatal("expected task to be disabled")
	}

	if err := run([]string{"enable", "-tasks", tasksPath, "-id", "manual-task"}); err != nil {
		t.Fatalf("enable task: %v", err)
	}
	tasks, err = store.LoadTasks(tasksPath)
	if err != nil {
		t.Fatalf("load tasks after enable: %v", err)
	}
	if !tasks[0].Enabled {
		t.Fatal("expected task to be enabled")
	}

	if err := run([]string{"delete", "-tasks", tasksPath, "-id", "manual-task"}); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	tasks, err = store.LoadTasks(tasksPath)
	if err != nil {
		t.Fatalf("load tasks after delete: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no tasks after delete, got: %#v", tasks)
	}
}

func TestAddCommandRejectsInvalidSchedule(t *testing.T) {
	tasksPath := filepath.Join(t.TempDir(), "tasks.json")

	err := run([]string{
		"add",
		"-tasks", tasksPath,
		"-id", "bad-task",
		"-command", "echo hello",
		"-schedule", "bad",
	})
	if err == nil {
		t.Fatal("expected invalid schedule error")
	}
}
