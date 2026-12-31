package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

var filepath string = "./userdata/data.json"

func verifyUserData() (bool, error) {
	_, err := os.Stat(filepath)
	if err == nil {
		return true, nil
	} else if errors.Is(err, os.ErrNotExist) {
		err = os.MkdirAll("./userdata/", 0o755)
		if err != nil {
			return false, err
		}

		myList := NewTaskList()
		err = myList.AddNewTask("Welcome To Task Hero", false)
		if err != nil {
			return false, err
		}

		data, err := json.MarshalIndent(myList.tasks, "", "  ")
		if err != nil {
			return false, err
		}

		// Write data onto json file
		err = os.WriteFile(filepath, data, 0o644)
		if err != nil {
			return false, err
		}
		return true, nil
	} else {
		return false, errors.New("unable to check file")
	}
}

func readUserData(myList *TaskList) error {
	// Check if User's data file exists
	_, err := verifyUserData()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	fmt.Printf("%d tasks: %+v, err: %v\n", len(tasks), tasks, err)

	for _, task := range tasks {
		if myList.AddNewTask(task.Title, task.IsComplete) != nil {
			return err
		}
	}

	return err
}

func SaveUserData(myList *TaskList, scanner *bufio.Scanner) error {
	// Check if User's data file exists
	_, err := verifyUserData()
	if err != nil {
		return err
	}

	// Clear file before save
	err = os.Truncate(filepath, 0)
	if err != nil {
		return err
	}

	// Convert slice to JSON formatted bytes
	data, err := json.MarshalIndent(myList.tasks, "", "  ")
	if err != nil {
		return err
	}

	// Write data onto json file
	err = os.WriteFile(filepath, data, 0o644)
	if err != nil {
		return err
	}

	fmt.Println("Saving Data...")
	fmt.Println("Press Enter to continue...")
	scanner.Scan()

	return nil
}
