package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// -------- STRUCT ----------
type Task []string
type TaskManager struct {
	Task Task
}

// -------- RECEIVER FUNCTIONS ----------
// add task
func (t *TaskManager) add(task string) {
	t.Task = append(t.Task, task)
}

// list task
func (t TaskManager) list() {
	for i, task := range t.Task {
		fmt.Printf("%v.%v\n", i, task)
	}
}

// clear
func (t *TaskManager) clear() {
	if len(t.Task) != 0 {
		t.Task = []string{}
	}
}

// exit
func (t *TaskManager) exit() {

}
func Println(i interface{}) {
	fmt.Println(i)
}

// --------- MAIN CLI ---------
func main() {
	task := TaskManager{}
	reader := bufio.NewReader(os.Stdin)
	Println("--Wlc to the TODO CLI Project--")
	Println("------------")

	// cli start here
	for {
		fmt.Print("Enter Your Command: ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)
		switch cmd {
		case "add":
			fmt.Print("Add task: ")
			t, _ := reader.ReadString('\n')
			t = strings.TrimSpace(t)
			task.add(t)
			Println("Task has been added..")
		case "list":
			task.list()
		case "clear":
			task.clear()
			Println("All task has been cleared..")
		case "exit":
			os.Exit(1)
			Println("Exit successfully")
		default:
			Println("Command is unknown..")
		}
	}

}
