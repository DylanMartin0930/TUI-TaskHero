package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Task struct {
	Title      string
	IsComplete bool
}

type TaskList struct {
	tasks []Task
}

func NewTaskList() *TaskList {
	newTL := new(TaskList)
	return newTL
}

func (tl *TaskList) AddNewTask(title string, isComplete bool) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("[AddNewTask-Error]::Cannot pass empty string")
	}

	tl.tasks = append(tl.tasks, Task{strings.TrimSpace(title), isComplete})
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

func (tl *TaskList) ToggleTask(index int) error {
	// If index is out of bounds
	err := tl.validIndex(index)
	if err != nil {
		return err
	}

	// Flip the value
	tl.tasks[index].IsComplete = !tl.tasks[index].IsComplete
	return nil
}

func completeTaskSymbol(item Task) string {
	if item.IsComplete {
		return "X"
	}
	return " "
}

func (tl TaskList) PrintTasks() {
	for index, item := range tl.tasks {
		fmt.Printf(" %v [%v] %v\n", index, completeTaskSymbol(item), item.Title)
	}
}
