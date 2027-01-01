package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var errInvalidTaskNumber = errors.New("invalid task number")
var errEmptyTaskTitle = errors.New("task title cannot be empty")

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

func validateTaskTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", errEmptyTaskTitle
	}
	return title, nil

}

func addTask(tasks []Task, title string) ([]Task, error) {
	title, err := validateTaskTitle(title)
	if err != nil {
		return tasks, err
	}
	return append(tasks, Task{Title: title}), nil
}

func getTaskIndex(tasks []Task, number int) (int, error) {
	if number < 1 {
		return -1, errors.New("task number must be positive")
	}

	if number > len(tasks) {
		return -1, errors.New("task number out of range")
	}

	return number - 1, nil
}

func completeTask(tasks []Task, number int) error {
	index, err := getTaskIndex(tasks, number)
	if err != nil {
		return err
	}
	if tasks[index].Done {
		return errors.New("task is already completed")
	}
	tasks[index].Done = true
	return nil
}

func deleteTask(tasks []Task, number int) ([]Task, error) {
	index, err := getTaskIndex(tasks, number)
	if err != nil {
		return tasks, err
	}
	updatedTasks := append(tasks[:index], tasks[index+1:]...)

	tasks[len(tasks)-1] = Task{}

	return updatedTasks, nil
}

func editTask(tasks []Task, number int, title string) error {
	index, err := getTaskIndex(tasks, number)
	if err != nil {
		return err
	}
	title, err = validateTaskTitle(title)
	if err != nil {
		return err
	}
	tasks[index].Title = title
	return nil
}

func readTaskNumber(scanner *bufio.Scanner) (int, error) {
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	number, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		return 0, errInvalidTaskNumber
	}

	return number, nil
}

func showMenu() {
	fmt.Println("1. Add Task")
	fmt.Println("2. Complete Task")
	fmt.Println("3. Delete Task")
	fmt.Println("4. Edit Task")
	fmt.Println("5. Exit")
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
			updatedTasks, err := addTask(tasks, scanner.Text())
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			tasks = updatedTasks
			fmt.Println("Task added successfully!")

		case "2":
			fmt.Print("Enter task number: ")
			number, err := readTaskNumber(scanner)
			if err != nil {
				if errors.Is(err, errInvalidTaskNumber) {
					fmt.Println("Error:", err)
					break
				}
				break menuLoop
			}
			if err := completeTask(tasks, number); err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Task completed successfully!")

		case "3":
			fmt.Print("Enter task number: ")
			number, err := readTaskNumber(scanner)
			if err != nil {
				if errors.Is(err, errInvalidTaskNumber) {
					fmt.Println("Error:", err)
					break
				}
				break menuLoop
			}
			updatedTasks, err := deleteTask(tasks, number)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			tasks = updatedTasks
			fmt.Println("Task deleted successfully!")

		case "4":
			fmt.Print("Enter task number: ")
			number, err := readTaskNumber(scanner)
			if err != nil {
				if errors.Is(err, errInvalidTaskNumber) {
					fmt.Println("Error:", err)
					break
				}
				break menuLoop
			}
			fmt.Print("Enter new task title: ")
			if !scanner.Scan() {
				break menuLoop
			}
			if err := editTask(tasks, number, scanner.Text()); err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Task updated successfully!")

		case "5":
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
