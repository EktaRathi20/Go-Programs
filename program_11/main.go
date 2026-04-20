package main

import "fmt"

// P-11 Grade calculator (marks → grade)
func main() {
	fmt.Print("Enter marks: ")
	var marks int
	fmt.Scanln(&marks)

	var grade string
	switch {
	case marks >= 90:
		grade = "A"
	case marks >= 80:
		grade = "B"
	case marks >= 70:
		grade = "C"
	case marks >= 60:
		grade = "D"
	default:
		grade = "F"
	}
	fmt.Println("Grade:", grade)
}
