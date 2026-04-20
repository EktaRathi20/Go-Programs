package main

import "fmt"

// P-23: Factorial of number
func main() {
	fmt.Print("Enter a number: ")
	var N int
	fmt.Scanln(&N)

	factorial := 1
	if N < 0 {
		fmt.Println("Factorial is not defined for negative numbers.")
		return
	} else if N == 0 {
		fmt.Println("Factorial of 0 is 1.")
		return
	} else {
		for i := 1; i <= N; i++ {
			factorial *= i
		}
		fmt.Printf("Factorial of %d is %d.\n", N, factorial)
	}
}
