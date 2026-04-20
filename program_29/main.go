package main

import "fmt"

// P-29 GCD of two numbers
func main() {
	fmt.Print("Enter two numbers:")
	var a, b int
	fmt.Scanln(&a, &b)

	for b != 0 {
		a, b = b, a%b
	}

	fmt.Printf("GCD is %d\n", a)
}
