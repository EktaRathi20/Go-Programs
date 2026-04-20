package main

import "fmt"

// P-19 Number sign (positive/negative/zero)
func main() {
	fmt.Print("Enter a number: ")
	var num float64
	fmt.Scan(&num)

	if num > 0 {
		fmt.Println("The number is positive.")
	} else if num < 0 {
		fmt.Println("The number is negative.")
	} else {
		fmt.Println("The number is zero.")
	}
}
