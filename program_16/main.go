package main

import "fmt"

// P-16: Find max of 4 numbers
func main() {
	fmt.Print("Enter 4 numbers: ")
	var a, b, c, d int
	fmt.Scan(&a, &b, &c, &d)

	max := a
	if b > max {
		max = b
	}
	if c > max {
		max = c
	}
	if d > max {
		max = d
	}

	fmt.Printf("The maximum number is: %d\n", max)
}
