package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sd09-scheduler/internal/executor"
	"sd09-scheduler/internal/task"
)

var (
	ErrTaskExists   = errors.New("task already exists")
	ErrTaskNotFound = errors.New("task not found")
)

type ExecutionRecord struct {
	TaskID     string               `json:"task_id"`
	TaskName   string               `json:"task_name"`
	Command    string               `json:"command"`
	Attempt    int                  `json:"attempt"`
	Status     task.ExecutionStatus `json:"status"`
	ExitCode   int                  `json:"exit_code"`
	Stdout     string               `json:"stdout"`
	Stderr     string               `json:"stderr"`
	StartedAt  time.Time            `json:"started_at"`
	FinishedAt time.Time            `json:"finished_at"`
}

func NewExecutionRecord(t task.Task, attempt int, result executor.Result) ExecutionRecord {
	status := task.ExecutionStatusFailed
	if result.Success() {
		status = task.ExecutionStatusSuccess
	}

	return ExecutionRecord{
		TaskID:     t.ID,
		TaskName:   t.Name,
		Command:    result.Command,
		Attempt:    attempt,
		Status:     status,
		ExitCode:   result.ExitCode,
		Stdout:     TrimOutput(result.Stdout),
		Stderr:     TrimOutput(result.Stderr),
		StartedAt:  result.StartedAt,
		FinishedAt: result.FinishedAt,
	}
}

func LoadTasks(path string) ([]task.Task, error) {
	var tasks []task.Task
	if err := readJSONFile(path, &tasks); err != nil {
		return nil, err
	}

	if tasks == nil {
		return []task.Task{}, nil
	}

	return tasks, nil
}

func SaveTasks(path string, tasks []task.Task) error {
	return writeJSONFile(path, tasks)
}

func AddTask(tasks []task.Task, newTask task.Task) ([]task.Task, error) {
	newTask.ID = strings.TrimSpace(newTask.ID)
	if newTask.ID == "" {
		return nil, errors.New("task id is required")
	}

	if strings.TrimSpace(newTask.Name) == "" {
		newTask.Name = newTask.ID
	}

	if err := newTask.Validate(); err != nil {
		return nil, err
	}

	if findTaskIndex(tasks, newTask.ID) >= 0 {
		return nil, fmt.Errorf("%w: %s", ErrTaskExists, newTask.ID)
	}

	return append(tasks, newTask), nil
}

func DeleteTask(tasks []task.Task, id string) ([]task.Task, error) {
	index := findTaskIndex(tasks, id)
	if index < 0 {
		return nil, fmt.Errorf("%w: %s", ErrTaskNotFound, id)
	}

	return append(tasks[:index], tasks[index+1:]...), nil
}

func SetTaskEnabled(tasks []task.Task, id string, enabled bool) ([]task.Task, error) {
	index := findTaskIndex(tasks, id)
	if index < 0 {
		return nil, fmt.Errorf("%w: %s", ErrTaskNotFound, id)
	}

	tasks[index].Enabled = enabled
	return tasks, nil
}

func LoadHistory(path string) ([]ExecutionRecord, error) {
	var history []ExecutionRecord
	if err := readJSONFile(path, &history); err != nil {
		return nil, err
	}

	if history == nil {
		return []ExecutionRecord{}, nil
	}

	return history, nil
}

func SaveHistory(path string, history []ExecutionRecord) error {
	return writeJSONFile(path, history)
}

func AppendHistory(path string, records ...ExecutionRecord) error {
	history, err := LoadHistory(path)
	if err != nil {
		return err
	}

	history = append(history, records...)
	return SaveHistory(path, history)
}

func readJSONFile(path string, target any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return nil
	}

	return json.Unmarshal(data, target)
}

func writeJSONFile(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	return os.WriteFile(path, data, 0644)
}

func TrimOutput(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 500 {
		return value
	}

	return value[:500]
}

func findTaskIndex(tasks []task.Task, id string) int {
	id = strings.TrimSpace(id)
	for i := range tasks {
		if tasks[i].ID == id {
			return i
		}
	}

	return -1
}
