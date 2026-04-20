package main

import "fmt"

// P9 - Reverse a number
func main() {
	fmt.Print("Enter a number: ")
	var num int
	fmt.Scan(&num)

	reverse := 0
	for num != 0 {
		digit := num % 10
		reverse = reverse*10 + digit
		num = num / 10
	}

	fmt.Printf("The reverse of the number is: %d\n", reverse)
}
