package main

import "fmt"

// P-28: Armstrong number
func main() {
	fmt.Print("Enter a number:")
	var n int
	fmt.Scanln(&n)

	sum := 0
	temp := n
	for temp > 0 {
		digit := temp % 10
		sum += digit * digit * digit
		temp /= 10
	}

	if sum == n {
		fmt.Printf("%d is an Armstrong number.\n", n)
	} else {
		fmt.Printf("%d is not an Armstrong number.\n", n)
	}
}
