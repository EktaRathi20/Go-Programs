package main

import "fmt"

// P6 Celsius to Fahrenheit converter (formula => "F = (C * 1.8) + 32")
func main() {
	fmt.Print("Enter temperature in Celsius: ")
	var celsius float64
	fmt.Scan(&celsius)

	fahrenheit := (celsius * 1.8) + 32
	fmt.Printf("Temperature in Fahrenheit: %.2f", fahrenheit)
}
