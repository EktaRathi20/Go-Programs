package main

import "fmt"

// P-20 Discount calculator
func main() {
	fmt.Print("Enter the original price: ")
	var originalPrice float64
	fmt.Scan(&originalPrice)

	fmt.Print("Enter the discount percentage: ")
	var discountPercentage float64
	fmt.Scan(&discountPercentage)

	discountedAmount := originalPrice * (discountPercentage / 100)

	sellingPrice := originalPrice - discountedAmount

	fmt.Printf("The discount amount is %.2f. Selling price after discount is: %.2f\n", discountedAmount, sellingPrice)
}
