package main

import "fmt"

// P2 - Take name + age input and print formatted output
func main() {
	fmt.Print("Please Enter your name: ")
	var name string
	fmt.Scan(&name)

	fmt.Print("Please enter your age: ")
	var age int
	fmt.Scan(&age)

	fmt.Printf("Hello %s, your age is %d", name, age)
}
