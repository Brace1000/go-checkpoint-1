package main

import (
	"fmt"
)

func main() {
	// Declare variables to store name and age
	var name string
	var age int

	// Ask the user for their name
	fmt.Print("Please enter your name: ")
	fmt.Scanln(&name) // Read the input and store it in the 'name' variable

	// Ask the user for their age
	fmt.Print("Please enter your age: ")
	fmt.Scanln(&age) // Read the input and store it in the 'age' variable

	// Print the name and age on separate lines
	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
}
