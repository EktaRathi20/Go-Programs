package main

import "fmt"

// P-17 Electricity bill calculator
func main() {
	fmt.Print("Enter the number of units consumed: ")
	var units float64
	fmt.Scan(&units)

	var bill float64
	if units <= 100 {
		bill = units * 1.50
	} else if units <= 200 {
		// First 100 units at 1.50 + remaining at 2.50
		bill = (100 * 1.50) + (units-100)*2.50
	} else {
		// First 100 at 1.50 + next 100 at 2.50 + remaining at 4.00
		bill = (100 * 1.50) + (100 * 2.50) + (units-200)*4.00
	}

	serviceChange := 50.0
	totalBill := bill + serviceChange

	fmt.Printf("Total Bill %2.f", totalBill)
}
