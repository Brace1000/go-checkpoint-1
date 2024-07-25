package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	s := os.Args[1]
	arrStr := []string{}
	word := ""
	for _, ch := range s {
		if ch == ' ' {
			// If the character is a space, append the current word to the slice
			// and reset the word variable to start a new word
			arrStr = append(arrStr, word)
			word = ""
		} else {
			// If the character is not a space, add it to the current word
			word += string(ch)
		}
	}

	// Append the last word to the slice (handles the case where there's no trailing space)
	arrStr = append(arrStr, word)
	for i := len(arrStr) - 1; i >= 0; i-- {
		printString(arrStr[i])
	}
	z01.PrintRune('\n')
}

func printString(s string) {
	for _, ch := range s {
		z01.PrintRune(ch)
	}
}
