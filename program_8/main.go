package main

import "fmt"

// P8 - Count digits in a number
func main() {
	fmt.Print("Enter a number: ")
	var num int64
	fmt.Scan(&num)

	count := 0
	for num != 0 {
		num = num / 10
		count++
	}

	fmt.Printf("The total digits in the number is: %d\n", count)
}
