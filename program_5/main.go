package main

import "fmt"

// P5 - Find largest of 3 numbers
func main() {
	fmt.Print("Enter first number: ")
	var num1 int
	fmt.Scan(&num1)

	fmt.Print("Enter second number: ")
	var num2 int
	fmt.Scan(&num2)

	fmt.Print("Enter third number: ")
	var num3 int
	fmt.Scan(&num3)

	if num1 > num2 && num1 > num3 {
		fmt.Printf("%d is the largest number", num1)
	}

	if num2 > num1 && num2 > num3 {
		fmt.Printf("%d is the largest number", num2)
	}

	if num3 > num1 && num3 > num2 {
		fmt.Printf("%d is the largest number", num3)
	}
}
