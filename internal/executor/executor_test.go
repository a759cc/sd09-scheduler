package executor

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

func TestExecuteSuccess(t *testing.T) {
	result, err := Execute(context.Background(), successCommand())
	if err != nil {
		t.Fatalf("expected successful command, got error: %v", err)
	}

	if !result.Success() {
		t.Fatalf("expected success result, got exit code %d", result.ExitCode)
	}

	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout hello, got %q", result.Stdout)
	}

	if result.Command == "" {
		t.Fatal("expected command to be recorded")
	}

	if result.StartedAt.IsZero() || result.FinishedAt.IsZero() {
		t.Fatal("expected execution timestamps to be recorded")
	}
}

func TestExecuteFailure(t *testing.T) {
	result, err := Execute(context.Background(), failureCommand())
	if err != nil {
		t.Fatalf("expected failed command to return result without execution error, got: %v", err)
	}

	if result.Success() {
		t.Fatal("expected failure result")
	}

	if result.ExitCode == 0 {
		t.Fatal("expected non-zero exit code")
	}
}

func TestExecuteRejectsEmptyCommand(t *testing.T) {
	if _, err := Execute(context.Background(), "  "); err == nil {
		t.Fatal("expected empty command to be rejected")
	}
}

func successCommand() string {
	if runtime.GOOS == "windows" {
		return "Write-Output hello"
	}

	return "printf hello"
}

func failureCommand() string {
	if runtime.GOOS == "windows" {
		return "exit 7"
	}

	return "exit 7"
}
