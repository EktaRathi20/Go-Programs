package main

import "fmt"

// P-26: Prime number check
func main() {
	println("Enter a number:")
	var num int
	fmt.Scanln(&num)

	if num <= 1 {
		fmt.Printf("%d is not a prime number.\n", num)
		return
	}

	isPrime := true
	for i := 2; i < num; i++ {
		if num%i == 0 {
			isPrime = false
			break
		}
	}

	if isPrime {
		fmt.Printf("%d is a prime number.\n", num)
	} else {
		fmt.Printf("%d is not a prime number.\n", num)
	}
}
