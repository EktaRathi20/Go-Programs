package main

import "fmt"

// P-13 Simple calculator using switch
func main() {
	fmt.Print("Enter first number: ")
	var num1 float64
	fmt.Scanln(&num1)

	fmt.Print("Enter second number: ")
	var num2 float64
	fmt.Scanln(&num2)

	fmt.Print("Enter operator (+, -, *, /): ")
	var operator string
	fmt.Scanln(&operator)

	var result float64
	switch operator {
	case "+":
		result = num1 + num2
	case "-":
		result = num1 - num2
	case "*":
		result = num1 * num2
	case "/":
		if num2 != 0 {
			result = num1 / num2
		}
	}

	fmt.Printf("result %2.f", result)
}
