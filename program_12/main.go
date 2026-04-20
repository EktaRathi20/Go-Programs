package main

import "fmt"

// P-12 Leap year checker
func main() {
	fmt.Print("Enter a year: ")
	var year int
	fmt.Scan(&year)
	if isleapYear(year) {
		fmt.Printf("%d is a leap year.\n", year)
	} else {
		fmt.Printf("%d is not a leap year.\n", year)
	}
}

func isleapYear(year int) bool {
	if year%4 == 0 {
		if year%100 == 0 {
			return year%400 == 0
		} else {
			return true
		}
	} else {
		return false
	}
}
