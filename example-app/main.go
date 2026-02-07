package main

import (
	"fmt"
	"os"
	"todoapp/commands"
)

func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}

	switch os.Args[1] {
	case "add":
		commands.Add(os.Args[2:])
	case "list":
		commands.List()
	case "done", "complete":
		commands.Done(os.Args[2:])
	case "delete", "remove":
		commands.Delete(os.Args[2:])
	case "update", "edit":
		commands.Update(os.Args[2:])
	case "help", "--help", "-h":
		showHelp()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		showHelp()
	}
}

func showHelp() {
	fmt.Println("Usage: todo <command> [arguments]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  add <description>     Add a new task")
	fmt.Println("  list                  List all tasks")
	fmt.Println("  done <num>            Mark task as complete")
	fmt.Println("  delete <num>          Delete a task")
	fmt.Println("  update <num> <desc>    Update task description")
	fmt.Println("  help                  Show this help")
}
