package main

import "fmt"

// P-24 Fibonacci series
func main() {
	fmt.Print("Enter a number: ")
	var N int
	fmt.Scanln(&N)

	a, b := 0, 1
	for i := 1; i <= N; i++ {
		if i == 1 {
			fmt.Print(a, " ")
			fmt.Print(b, " ")
		} else {
			c := a + b
			fmt.Print(c, " ")
			a = b
			b = c
		}

	}
}
