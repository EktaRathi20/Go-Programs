package main

import "fmt"

// P-18 Check triangle type (equilateral, etc.)
func main() {
	fmt.Print("Enter the lengths of the three sides of the triangle: ")
	var a, b, c float64
	fmt.Scan(&a, &b, &c)

	if a == b && b == c {
		fmt.Println("The triangle is equilateral.")
	} else if a == b || b == c || a == c {
		fmt.Println("The triangle is isosceles.")
	} else {
		fmt.Println("The triangle is scalene.")
	}
}
