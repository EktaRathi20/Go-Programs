package main

import "fmt"

// P-27: Print all primes till N
func main() {
	fmt.Print("Enter a number:")
	var n int
	fmt.Scanln(&n)

	for i := 2; i <= n; i++ {
		isPrime := true
		for j := 2; j < i; j++ {
			if i%j == 0 {
				isPrime = false
				break
			}
		}

		if isPrime {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println("Done!")
}
