package main

import "fmt"

// P3 - Swap two numbers (without temp variable)
func main() {
	fmt.Print("Enter first number: ")
	var first int
	fmt.Scan(&first) // 10

	fmt.Print("Enter second number: ")
	var second int
	fmt.Scan(&second) // 99

	first = first + second  // 109 // 10
	second = first - second // 10
	first = first - second  // 99

	fmt.Printf("After swapping, first number is %d and second number is %d", first, second)

}
