package task

import (
	"strings"
	"testing"
)

func TestTaskValidateAcceptsValidTask(t *testing.T) {
	task := Task{
		ID:                   "task-1",
		Name:                 "hello",
		Command:              "echo hello",
		Schedule:             "@every 10s",
		Enabled:              true,
		MaxRetries:           2,
		RetryIntervalSeconds: 5,
	}

	if err := task.Validate(); err != nil {
		t.Fatalf("expected valid task, got error: %v", err)
	}
}

func TestTaskValidateRejectsMissingCommand(t *testing.T) {
	task := Task{
		Schedule: "@every 10s",
	}

	err := task.Validate()
	if err == nil {
		t.Fatal("expected missing command error")
	}

	if !strings.Contains(err.Error(), "command") {
		t.Fatalf("expected command error, got: %v", err)
	}
}

func TestTaskValidateRejectsMissingSchedule(t *testing.T) {
	task := Task{
		Command: "echo hello",
	}

	err := task.Validate()
	if err == nil {
		t.Fatal("expected missing schedule error")
	}

	if !strings.Contains(err.Error(), "schedule") {
		t.Fatalf("expected schedule error, got: %v", err)
	}
}

func TestTaskValidateRejectsNegativeRetryConfig(t *testing.T) {
	tests := []struct {
		name string
		task Task
		want string
	}{
		{
			name: "negative max retries",
			task: Task{
				Command:    "echo hello",
				Schedule:   "@every 10s",
				MaxRetries: -1,
			},
			want: "max retries",
		},
		{
			name: "negative retry interval",
			task: Task{
				Command:              "echo hello",
				Schedule:             "@every 10s",
				RetryIntervalSeconds: -1,
			},
			want: "retry interval",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.task.Validate()
			if err == nil {
				t.Fatal("expected retry config error")
			}

			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got: %v", tc.want, err)
			}
		})
	}
}

func TestTaskStatus(t *testing.T) {
	if got := (Task{Enabled: true}).Status(); got != TaskStatusEnabled {
		t.Fatalf("expected enabled status, got %q", got)
	}

	if got := (Task{Enabled: false}).Status(); got != TaskStatusDisabled {
		t.Fatalf("expected disabled status, got %q", got)
	}
}
