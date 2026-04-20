package main

import "fmt"

// P-14 Check vowel or consonant
func main() {
	fmt.Print("Enter a character: ")
	var char string
	fmt.Scanln(&char)

	switch char {
	case "a", "e", "i", "o", "u", "A", "E", "I", "O", "U":
		fmt.Printf("%s is a vowel.", char)
	default:
		fmt.Printf("%s is a consonant.", char)
	}
}
