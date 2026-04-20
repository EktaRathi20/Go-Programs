package main

import "fmt"

// P-10 Palindrome number check
func main() {
	fmt.Print("Enter a number:")
	var num int
	fmt.Scanln(&num)

	// palindrome is a number that reads the same backward as forward
	originalNum := num
	reverse := 0
	for num != 0 {
		reverse = reverse*10 + num%10
		num /= 10
	}

	fmt.Printf("Reversed number: %d %d \n", reverse, originalNum)
	if reverse == originalNum {
		fmt.Println("The number is a palindrome.")
	} else {
		fmt.Println("The number is not a palindrome.")
	}
}
