package main

import (
	"github.com/01-edu/z01"
	"github.com/01-edu/go-tests/lib/challenge"
)

func main() {
	combinations := ""

	for i := '9'; i >= '0'; i-- {
		for j := i - 1; j >= '0'; j-- {
			for k := j - 1; k >= '0'; k-- {
				z01.PrintRune(i)
				z01.PrintRune(j)
				z01.PrintRune(k)
				if i != '2' || k != '1' || j != '0' {
					z01.PrintRune(' ')
					z01.PrintRune(',')
				}
			}
		}
		for _, ch := range combinations {
			z01.PrintRune(ch)
		}
	   z01.PrintRune('\n')
	}

	

	challenge.Program("printrevcomb")
}