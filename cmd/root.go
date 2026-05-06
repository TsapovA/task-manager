package cmd

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"task-manager/internal/model"
	"task-manager/internal/repository"
	"task-manager/internal/service"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

const dueDateLayout = "2006-01-02"

var priorityFlag = model.Medium

// svc is package-level — commands share it (wired once in Execute())
var svc *service.TaskService

var rootCmd = &cobra.Command{
	Use:   "task",
	Short: "A simple CLI task manager",
}

var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error { // RunE returns an error
		desc, _ := cmd.Flags().GetString("description")

		var duePtr *time.Time
		if cmd.Flags().Changed("due") {
			due, _ := cmd.Flags().GetTime("due")
			duePtr = &due
		}

		task, err := svc.Add(args[0], desc, duePtr, priorityFlag)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Task created: %s (id: %s)\n", task.Title, task.ID[:8])
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		pending, _ := cmd.Flags().GetBool("pending")
		tasks, err := svc.List(pending)
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		// tabwriter aligns columns — like printf with elastic tab stops
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tTITLE\tSTATUS\tCREATED\tDUE_DATE\tPRIORITY")

		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Priority > tasks[j].Priority
		})

		for _, t := range tasks {
			status := "[ ]"
			if t.Done {
				status = "[✓]"
			}
			var due = "nil"
			if t.DueDate != nil {
				due = t.DueDate.Format(dueDateLayout)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
				t.ID[:8], t.Title, status, t.CreatedAt.Format(dueDateLayout), due, t.Priority)
		}
		w.Flush()
		return nil
	},
}

var completeCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Mark a task as done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		err := svc.Complete(args[0])
		if errors.Is(err, repository.ErrNotFound) {
			// Distinguish "not found" from other errors — like catching a specific exception
			fmt.Println("Task not found. Use 'task list' to see available IDs.")
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Printf("✓ Task %s marked as done.\n", args[0])
		return nil
	},
}

// Execute is called from main.go — the single public entry point
func Execute(filePath string) {
	repo := repository.NewFileRepository(filePath)
	svc = service.NewTaskService(repo)

	addCmd.Flags().StringP("description", "d", "", "Task description")
	addCmd.Flags().TimeP("due", "u", time.Time{}, []string{dueDateLayout}, "Task due date (optional, format: 2006-01-02)")

	addCmd.Flags().VarP(&priorityValue{&priorityFlag}, "priority", "p", "Task priority (low, medium, high)")

	listCmd.Flags().BoolP("pending", "p", false, "Show only pending tasks")

	rootCmd.AddCommand(addCmd, listCmd, completeCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
