package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"sd09-scheduler/internal/scheduler"
	"sd09-scheduler/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "run":
		return runScheduler(args[1:])
	case "list":
		return listTasks(args[1:])
	case "history":
		return listHistory(args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runScheduler(args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	tasksPath := flags.String("tasks", "tasks.json", "path to tasks json file")
	historyPath := flags.String("history", "history.json", "path to history json file")
	duration := flags.Duration("duration", 0, "optional run duration, for example 15s")
	if err := flags.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()
	cancel := func() {}
	if *duration > 0 {
		ctx, cancel = context.WithTimeout(ctx, *duration)
	}
	defer cancel()

	fmt.Printf("scheduler started: tasks=%s history=%s\n", *tasksPath, *historyPath)
	if *duration > 0 {
		fmt.Printf("scheduler will stop after %s\n", duration.String())
	}

	runner := scheduler.Runner{
		TasksPath:   *tasksPath,
		HistoryPath: *historyPath,
		Tick:        time.Second,
		Writer:      os.Stdout,
	}

	return runner.Run(ctx)
}

func listTasks(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	tasksPath := flags.String("tasks", "tasks.json", "path to tasks json file")
	if err := flags.Parse(args); err != nil {
		return err
	}

	tasks, err := store.LoadTasks(*tasksPath)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		fmt.Println("no tasks")
		return nil
	}

	for _, task := range tasks {
		fmt.Printf("%s\t%s\t%s\t%s\tenabled=%v\tnext=%s\n",
			task.ID,
			task.Name,
			task.Schedule,
			task.Command,
			task.Enabled,
			task.NextRunAt.Format(time.RFC3339),
		)
	}

	return nil
}

func listHistory(args []string) error {
	flags := flag.NewFlagSet("history", flag.ContinueOnError)
	historyPath := flags.String("history", "history.json", "path to history json file")
	if err := flags.Parse(args); err != nil {
		return err
	}

	history, err := store.LoadHistory(*historyPath)
	if err != nil {
		return err
	}

	if len(history) == 0 {
		fmt.Println("no history")
		return nil
	}

	for _, record := range history {
		fmt.Printf("%s\t%s\tattempt=%d\texit=%d\t%s\tstdout=%q\tstderr=%q\n",
			record.TaskID,
			record.Status,
			record.Attempt,
			record.ExitCode,
			record.FinishedAt.Format(time.RFC3339),
			record.Stdout,
			record.Stderr,
		)
	}

	return nil
}

func printUsage() {
	fmt.Println("SD-09 Task Scheduler")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  scheduler run [-duration 15s] [-tasks tasks.json] [-history history.json]")
	fmt.Println("  scheduler list [-tasks tasks.json]")
	fmt.Println("  scheduler history [-history history.json]")
}
