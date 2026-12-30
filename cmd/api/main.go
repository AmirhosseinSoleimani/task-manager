package main

import "fmt"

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
}

func addTask(tasks []Task, title string) []Task {
	task := Task{
		Title: title,
		Done:  false,
	}

	return append(tasks, task)
}

func main() {

	var tasks []Task

	tasks = addTask(tasks, "Learn Golang")
	tasks = addTask(tasks, "Learn Docker")
	tasks = addTask(tasks, "Learn Git")

	tasks[1].Done = true
	listTasks(tasks)
}
