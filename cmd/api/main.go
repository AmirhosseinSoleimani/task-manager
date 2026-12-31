package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type Task struct {
	Title string
	Done  bool
}

func listTasks(tasks []Task) {
	fmt.Println("==== Task Manager ====")
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	for i, task := range tasks {
		status := " "
		if task.Done {
			status = "x"
		}

		fmt.Printf("%d. [%s] %s\n", i+1, status, task.Title)
	}
	fmt.Println()
	fmt.Println("Total tasks:", len(tasks))
	fmt.Println()
	fmt.Println("==================================")
	fmt.Println()
}

func addTask(tasks []Task, title string) []Task {
	task := Task{
		Title: title,
		Done:  false,
	}

	return append(tasks, task)
}

func completeTask(tasks []Task, number int) error {
	if number <= 0 {
		return errors.New("task number must be positive")
	}
	if number > len(tasks) {
		return errors.New("task number out of range")
	}
	if tasks[number-1].Done {
		return errors.New("task was done")
	}

	tasks[number-1].Done = true
	return nil

}

func showMenu() {
	fmt.Println("1. Add Task")
	fmt.Println("2. Complete Task")
	fmt.Println("3. Exit")

	fmt.Println()
	fmt.Println("Enter your choice: ")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var choice string
	var tasks []Task

	tasks = addTask(tasks, "Learn Golang")
	tasks = addTask(tasks, "Learn Docker")
	tasks = addTask(tasks, "Learn Git")
	listTasks(tasks)
	showMenu()

	for {

		if !scanner.Scan() {
			break
		}
		choice = scanner.Text()

		if choice == "1" {
			fmt.Println("Add task selected")
		} else if choice == "2" {
			fmt.Println("Complete task selected")
		} else if choice == "3" {
			fmt.Println("Goodbye!")
			break
		} else {
			fmt.Println("Invalid choice")
		}
	}
}
