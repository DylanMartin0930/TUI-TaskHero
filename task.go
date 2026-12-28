package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Task struct {
	title      string
	isComplete bool
}

type TaskList struct {
	tasks []Task
}

func NewTaskList() *TaskList {
	newTL := new(TaskList)
	return newTL
}

func (tl *TaskList) AddNewTask(title string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("[AddNewTask-Error]::Cannot pass empty string")
	}

	tl.tasks = append(tl.tasks, Task{strings.TrimSpace(title), false})
	return nil
}

func (tl TaskList) validIndex(index int) error {
	if index >= len(tl.tasks) || index < 0 {
		return fmt.Errorf("[Error]::Invalid Index {%v}", index)
	}
	return nil
}

func (tl *TaskList) DeleteTask(index int) error {
	// If index is out of bounds
	err := tl.validIndex(index)
	if err != nil {
		return err
	}

	tl.tasks = slices.Delete(tl.tasks, index, index+1)
	return nil
}

func (tl *TaskList) CompleteTask(index int) error {
	// If index is out of bounds
	err := tl.validIndex(index)
	if err != nil {
		return err
	}

	tl.tasks[index].isComplete = true
	return nil
}

func (tl TaskList) PrintTasks() {
	fmt.Printf("%v\n", tl.tasks)
}
