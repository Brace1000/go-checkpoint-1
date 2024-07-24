 package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	input := os.Args[1]
	
	// Calculate the length of the input string
	length := 0
	for range input {
		length++
	}

	// Function to print a substring in reverse
	printReverse := func(start, end int) {
		for i := end; i >= start; i-- {
			z01.PrintRune(rune(input[i]))
		}
	}

	// Start scanning from the end of the string
	end := length - 1
	for end >= 0 {
		if input[end] == ' ' {
			end-- // Skip spaces
		}
		start := end
		for start >= 0 && input[start] != ' ' {
			start--
		}
		start++
		printReverse(start, end)
		if start > 0 {
			z01.PrintRune(' ')
		}
		end = start - 2
	}

	// Print newline
	z01.PrintRune('\n')
}
