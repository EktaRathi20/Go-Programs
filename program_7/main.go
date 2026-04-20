package main

import "fmt"

// P7 - Simple interest calculator formula = (P x R x T) / 100
func main() {
	fmt.Print("Enter the principal amount: ")
	var principal float64
	fmt.Scanln(&principal)

	fmt.Print("Enter the rate of interest: ")
	var rate float64
	fmt.Scanln(&rate)

	fmt.Print("Enter the time in years: ")
	var time float64
	fmt.Scanln(&time)

	simpleInterest := (principal * rate * time) / 100
	fmt.Printf("The simple interest is: %.2f\n", simpleInterest)
}
