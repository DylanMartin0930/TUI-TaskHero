package main

import (
	"fmt"
)

func main() {
	myList := NewTaskList()
	err := myList.AddNewTask("buy milk")
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	err = myList.AddNewTask("call mom")
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	err = myList.AddNewTask("buy milk")
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	err = myList.CompleteTask(2)
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	myList.PrintTasks()

	err = myList.DeleteTask(10)
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	myList.PrintTasks()
}
