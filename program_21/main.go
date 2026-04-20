package main

import "fmt"

// P-21: Print 1 to N
func main() {

	fmt.Print("Enter a number: ")
	var N int
	fmt.Scanln(&N)

	for i := 1; i <= N; i++ {
		fmt.Print(i, " ")
	}
}
