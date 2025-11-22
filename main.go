package main

import (
	"bufio"
	"fmt"
	"os"
)

type Task struct{
	ID          int
	Description string
	Completed   bool
}

type TodoList struct{
	Tasks []Task
}

func (l * TodoList) Add(description string){
	newTask := Task{
		ID:		  len(l.Tasks) + 1,
		Description: description,
		Completed:   false,
	}

	l.Tasks = append(l.Tasks, newTask)
	fmt.Println("Added: %s\n", description)
}

// MarkComplete modifies a specific task inside the list
func (l *TodoList) MarkComplete(id int) {
	for i, task := range l.Tasks {
		if task.ID == id {
			// We modify the index directly
			l.Tasks[i].Completed = true
			fmt.Printf("Task %d marked as complete.\n", id)
			return
		}
	}
	fmt.Println("Task not found.")
}

// List is a method just to read data, but usually we keep pointers for consistency
func (l *TodoList) List() {
	fmt.Println("\n--- Your Tasks ---")
	for _, task := range l.Tasks {
		status := "[ ]"
		if task.Completed {
			status = "[X]"
		}
		fmt.Printf("%d. %s %s\n", task.ID, status, task.Description)
	}
	fmt.Println("------------------")
}

func main() {
	// Instantiate the struct
	// The & symbol creates a pointer to the instance immediately
	todoManager := &TodoList{}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n1. Add Task | 2. List Tasks | 3. Complete Task | 4. Quit")
		fmt.Print("Choose an option: ")
		
		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Print("Enter task description: ")
			scanner.Scan()
			desc := scanner.Text()
			todoManager.Add(desc) // Calling the method

		case "2":
			todoManager.List()

		case "3":
			fmt.Print("Enter ID to complete: ")
			scanner.Scan()
			var id int
			// Simply using Scanf for integer parsing here for brevity
			fmt.Sscan(scanner.Text(), &id) 
			todoManager.MarkComplete(id)

		case "4":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}