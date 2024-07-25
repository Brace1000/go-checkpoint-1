package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	
	word := ""
	arrStr := []string{}
	s := os.Args[1]

	for _, ch := range s {
		if ch == ' ' {
			if word == "" {
				continue
			} else {
				arrStr = append(arrStr, word)
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	if word != "" {
		arrStr = append(arrStr, word)
	}

	for i, strWord := range arrStr {
		printString(strWord)

		if i < len(arrStr) -1 {
			printString("   ")
		}

	}

	z01.PrintRune('\n')

}

func printString(s string) {
	for _, ch := range s {
		z01.PrintRune(ch)
	}

}