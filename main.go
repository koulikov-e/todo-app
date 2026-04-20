package main

import "fmt"

// Task represents a single to-do item
type Task struct {
	ID   int
	Name string
	Done bool
}

// printTasks displays all tasks in the list
func printTasks(tasks []Task) {
	fmt.Println("\n--- Your To-Do List ---")
	for _, task := range tasks {
		status := "[ ]" // not done
		if task.Done {
			status = "[x]" // done
		}
		fmt.Printf("%s %d. %s\n", status, task.ID, task.Name)
	}
	fmt.Println("----------------------")
}

func main() {
	// Create a slice (list) of tasks
	tasks := []Task{
		{ID: 1, Name: "Learn Go basics", Done: true},
		{ID: 2, Name: "Learn Git", Done: false},
		{ID: 3, Name: "Build a project", Done: false},
		{ID: 4, Name: "Push code to GitHub", Done: false},
	}

	printTasks(tasks)
}
