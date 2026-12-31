package main

import (
	"bufio"
	"fmt"
)

func InputHandler(myList *TaskList, index int, err error, scanner *bufio.Scanner) {
	if err != nil {
		fmt.Print("\033[H\033[2J") // clear terminal
		fmt.Println("Invalid Input")
		fmt.Println("Press Enter to continue... ")
		scanner.Scan()
	} else {
		if err != nil {
			fmt.Print("\033[H\033[2J") // clear terminal
			fmt.Println(err)
			fmt.Println("Press Enter to continue... ")
			scanner.Scan()
		}
	}
}
