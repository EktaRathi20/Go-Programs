package main

import "fmt"

// P-15 Menu-driven program (basic CLI)
func main() {
	for {
		// Display menu options
		println("Menu:")
		println("1. Option 1")
		println("2. Option 2")
		println("3. Exit")
		print("Enter your choice: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			fmt.Println("You selected Option 1.")
		case 2:
			fmt.Println("You selected Option 2.")
		case 3:
			fmt.Println("Exiting the program. Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
