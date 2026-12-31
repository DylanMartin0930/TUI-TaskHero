package main

import (
	"encoding/json"
	"errors"
	"os"
)

var filepath string = "./userdata/data.json"

func ensureUserData() (bool, error) {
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
	_, err := ensureUserData()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return err
	}

	for _, task := range tasks {
		err = myList.AddNewTask(task.Title, task.IsComplete)
		if err != nil {
			return err
		}
	}

	return err
}

func SaveUserData(myList *TaskList) error {
	// Check if User's data file exists
	_, err := ensureUserData()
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

	return err
}
