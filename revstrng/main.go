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
			arrStr = append(arrStr, word)
			word = ""
		} else {
			word += string(ch)
		}
	}
	arrStr = append(arrStr, word)

	for i := len(arrStr) -1; i >= 0; i-- {
		printString(arrStr[i])
		printString("   ")
	}
	z01.PrintRune('\n')
}

func printString(s string) {
	for _, ch := range s {
		z01.PrintRune(ch)
	}
}

