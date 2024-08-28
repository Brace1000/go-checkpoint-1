package main

import (
	

	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/lib/random"
	"github.com/01-edu/go-tests/solutions"
)

func Itoa(n int) string {
	sign := ""
	str := ""
	if n == 0 {
		return "0"
	}
	if n < 0 {
		sign = "-"
		n = -n
	}

	for n > 0 {
		str = string(rune(n%10+'0')) + str
		n /= 10
	}
	return sign + str
}
func main() {
	for i := 0; i < 50; i++ {
		challenge.Function("Itoa", Itoa, solutions.Itoa, random.Int())
	}
}