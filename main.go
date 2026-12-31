package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var options []string = []string{"n.Create Task", "d. Delete Task", "t. Toggle Task", "s. Save", "q. Quit"}

func MainMenu(myList *TaskList) {
	fmt.Println("--- Task Hero --- ") // header
	myList.PrintTasks()
}

func createMenu(myList *TaskList, scanner *bufio.Scanner) {
	fmt.Print("\033[H\033[2J")            // clear terminal
	fmt.Println("--- [Create Task] --- ") // header
	myList.PrintTasks()

	fmt.Print("\n")

	fmt.Print("Enter Title: ")
	scanner.Scan()
	input := scanner.Text()
	err := myList.AddNewTask(input, false)
	if err != nil {
		fmt.Print("\033[H\033[2J") // clear terminal
		fmt.Println("Invalid Input")
		fmt.Println("Press Enter to continue... ")
		scanner.Scan()
	}
}

func deleteMenu(myList *TaskList, scanner *bufio.Scanner) {
	fmt.Print("\033[H\033[2J")           // clear terminal
	fmt.Println("--- [Delete Task] ---") // header
	myList.PrintTasks()

	fmt.Print("\n")

	fmt.Print("Enter Index: ")
	scanner.Scan()

	input := strings.TrimSpace(scanner.Text())
	index, err := strconv.Atoi(input)
	if err != nil {
		fmt.Print("\033[H\033[2J") // clear terminal
		fmt.Println("Invalid Input")
		fmt.Println("Press Enter to continue... ")
		scanner.Scan()
	} else {
		err = myList.DeleteTask(index)
		if err != nil {
			fmt.Print("\033[H\033[2J") // clear terminal
			fmt.Println(err)
			fmt.Println("Press Enter to continue... ")
			scanner.Scan()
		}
	}
}

func ToggleMenu(myList *TaskList, scanner *bufio.Scanner) {
	fmt.Print("\033[H\033[2J")           // clear terminal
	fmt.Println("--- [Toggle Task] ---") // header
	myList.PrintTasks()

	fmt.Print("\n")

	fmt.Print("Enter Index: ")
	scanner.Scan()

	input := strings.TrimSpace(scanner.Text())
	index, err := strconv.Atoi(input)
	if err != nil {
		fmt.Print("\033[H\033[2J") // clear terminal
		fmt.Println("Invalid Input")
		fmt.Println("Press Enter to continue... ")
		scanner.Scan()
	} else {
		err = myList.ToggleTask(index)
		if err != nil {
			fmt.Print("\033[H\033[2J") // clear terminal
			fmt.Println(err)
			fmt.Println("Press Enter to continue... ")
			scanner.Scan()
		}
	}
}

func main() {
	appState := true

	// Example Tasks to work with
	myList := NewTaskList()
	// myList.AddNewTask("Buy milk")
	// myList.AddNewTask("Call mom")
	// myList.AddNewTask("Get Gas")
	err := readUserData(myList)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}

	// Enable user input from terminal
	scanner := bufio.NewScanner(os.Stdin)

	for appState {
		// Clear terminal
		fmt.Print("\033[H\033[2J")
		MainMenu(myList)

		fmt.Print("\n")
		fmt.Println(options)
		fmt.Print("\n")

		fmt.Print("Enter Input: ")

		if scanner.Scan() {
			input := scanner.Text()

			switch input {
			case "n":
				createMenu(myList, scanner)

			case "d":
				deleteMenu(myList, scanner)

			case "t":
				ToggleMenu(myList, scanner)

			case "s":
				err := SaveUserData(myList)
				if err != nil {
					fmt.Print("\033[H\033[2J") // clear terminal
					fmt.Println("Saving Failed. Please Try Again.")
					fmt.Println("Press Enter To Continue...")
					scanner.Scan()
				} else {
					fmt.Print("\033[H\033[2J") // clear terminal
					fmt.Println("Save Successful..")
					fmt.Println("Press Enter To Continue...")
					scanner.Scan()
				}

			case "q":
				appState = false

			default:
				fmt.Print("\033[H\033[2J") // clear terminal
				fmt.Println("Invalid Option")
				fmt.Println("Press Enter To Continue...")
				scanner.Scan()
			}
		} else {
			appState = false
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
	}
}
