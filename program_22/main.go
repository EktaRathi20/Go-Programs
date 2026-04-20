package main

import "fmt"

// P-22: Sum of first N numbers
func main() {
	fmt.Print("Enter a number: ")
	var N int
	fmt.Scanln(&N)

	sum := 0
	for i := 1; i <= N; i++ {
		sum += i
	}
	fmt.Println("Sum:", sum)
}
