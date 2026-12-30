package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func main() {
	task := Task{
		Title: "Golang",
		Done:  false,
	}

	fmt.Println(task)
}
