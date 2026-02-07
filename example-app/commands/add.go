package commands

import (
	"fmt"
	"os"
	"strconv"
	"todoapp/models"
	"todoapp/store"
)

func Add(args []string) {
	if len(args) == 0 || args[0] == "" {
		fmt.Println("Error: Task cannot be empty")
		fmt.Println("Usage: todo add <task description>")
		os.Exit(1)
	}

	tasks, err := store.LoadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	newID := 1
	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	task := models.Task{
		ID:          newID,
		Description: args[0],
		Completed:   false,
	}

	tasks = append(tasks, task)
	if err := store.SaveTasks(tasks); err != nil {
		fmt.Printf("Error saving task: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Added: %s\n", task.Description)
}

func List() {
	tasks, err := store.LoadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks yet")
		return
	}

	for _, task := range tasks {
		status := "[ ]"
		if task.Completed {
			status = "[x]"
		}
		fmt.Printf("%d. %s %s\n", task.ID, status, task.Description)
	}
}

func Done(args []string) {
	if len(args) == 0 {
		fmt.Println("Error: Task number required")
		fmt.Println("Usage: todo done <task number>")
		os.Exit(1)
	}

	num, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Error: Invalid task number: %s\n", args[0])
		os.Exit(1)
	}

	tasks, err := store.LoadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	found := false
	for i, task := range tasks {
		if task.ID == num {
			if task.Completed {
				fmt.Printf("Task %d already completed\n", num)
				return
			}
			tasks[i].Completed = true
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task %d not found\n", num)
		os.Exit(1)
	}

	if err := store.SaveTasks(tasks); err != nil {
		fmt.Printf("Error saving tasks: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Completed: %s\n", args[0])
}

func Delete(args []string) {
	if len(args) == 0 {
		fmt.Println("Error: Task number required")
		fmt.Println("Usage: todo delete <task number>")
		os.Exit(1)
	}

	num, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Error: Invalid task number: %s\n", args[0])
		os.Exit(1)
	}

	tasks, err := store.LoadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	idx := -1
	for i, task := range tasks {
		if task.ID == num {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Printf("Task %d not found\n", num)
		os.Exit(1)
	}

	deleted := tasks[idx]
	tasks = append(tasks[:idx], tasks[idx+1:]...)
	if err := store.SaveTasks(tasks); err != nil {
		fmt.Printf("Error saving tasks: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Deleted: %s\n", deleted.Description)
}

func Update(args []string) {
	if len(args) < 2 {
		fmt.Println("Error: Task number and description required")
		fmt.Println("Usage: todo update <task number> <new description>")
		os.Exit(1)
	}

	num, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Error: Invalid task number: %s\n", args[0])
		os.Exit(1)
	}

	tasks, err := store.LoadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	found := false
	for i, task := range tasks {
		if task.ID == num {
			tasks[i].Description = args[1]
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task %d not found\n", num)
		os.Exit(1)
	}

	if err := store.SaveTasks(tasks); err != nil {
		fmt.Printf("Error saving tasks: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated: %s\n", args[1])
}
