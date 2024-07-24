package main

import "fmt"

func Sqrt(nb int) int {
	if nb < 0 {
		return 0 // Square root of negative numbers is undefined
	}

	for i := 0; i*i <= nb; i++ {
		if i*i == nb {
			return i // Found the integer square root
		}
	}

	return 0 // No integer square root found
}

func main() {
	fmt.Println(Sqrt(4)) // 2
	fmt.Println(Sqrt(3)) // 0
}
