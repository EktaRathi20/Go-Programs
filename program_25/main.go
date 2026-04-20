package main

import "fmt"

// P-25 Multiplication table
func main() {
	println("Enter a number:")
	var num int
	fmt.Scanln(&num)

	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", num, i, num*i)
	}
}
