package main

import "fmt"

type Task struct {
	Title string
	Done  bool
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

	fmt.Println(tasks)
	fmt.Println("Total tasks:", len(tasks))
}
