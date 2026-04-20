package main

import "fmt"

// P4 -  Check even or odd
func main() {
	fmt.Print("Enter a number: ")
	var num int
	fmt.Scan(&num)

	if num%2 == 0 {
		fmt.Printf("%d is an even number", num)
	} else {
		fmt.Printf("%d is an odd number", num)
	}
}
