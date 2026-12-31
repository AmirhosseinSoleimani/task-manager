package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	Title string
	Done  bool
}

func listTasks(tasks []Task) {
	fmt.Println("==== Task Manager ====")

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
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

func addTask(tasks []Task, title string) ([]Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return tasks, errors.New("task title cannot be empty")
	}
	return append(tasks, Task{Title: title}), nil
}

func completeTask(tasks []Task, number int) error {
	if number <= 0 {
		return errors.New("task number must be positive")
	}
	if number > len(tasks) {
		return errors.New("task number out of range")
	}

	index := number - 1

	if tasks[index].Done {
		return errors.New("task is already completed")
	}

	tasks[index].Done = true
	return nil
}

func showMenu() {
	fmt.Println("1. Add Task")
	fmt.Println("2. Complete Task")
	fmt.Println("3. Exit")
	fmt.Println()
	fmt.Print("Enter your choice: ")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	tasks := []Task{
		{Title: "Learn Golang"},
		{Title: "Learn Docker"},
		{Title: "Learn Git"},
	}

menuLoop:
	for {
		listTasks(tasks)
		showMenu()

		if !scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter task title: ")
			if !scanner.Scan() {
				break menuLoop
			}
			updateTasks, err := addTask(tasks, scanner.Text())
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				tasks = updateTasks
				fmt.Println("Task added successfully!")
			}

		case "2":
			fmt.Print("Enter task number: ")
			if !scanner.Scan() {
				break menuLoop
			}
			number, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Error: Invalid task number")
				break
			}
			if err := completeTask(tasks, number); err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Task Completed successfully!")

		case "3":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice")
		}

		fmt.Println()

	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}
