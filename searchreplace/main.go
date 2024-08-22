package main

import (
	"os"

	"github.com/01-edu/z01"
	
)


func main() {
	if len(os.Args) == 4 {
		s := []rune(os.Args[1])
		oldRune := []rune(os.Args[2])[0]
		newRune := []rune(os.Args[3])[0]

		for i, r := range s {
			if r == oldRune {
				s[i] = newRune
			}
		}

		for _, r := range s {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}

}

