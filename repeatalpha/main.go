package main

import (
	"os"
	"github.com/01-edu/z01"
)
func main() {
	if len(os.Args) != 2 {
		z01.PrintRune('\n')
		return
	}
	input := os.Args[1]
	for _, char := range input {
		repeat := 1
		if char >= 'a' && char <= 'z' {
			repeat = int(char - 'a' + 1)
		} else if char >= 'A' && char <= 'Z' {
			repeat = int(char - 'A' + 1)
		}
		for i := 0; i < repeat; i++ {
			z01.PrintRune(char)
		}
	}
	z01.PrintRune('\n')
}
