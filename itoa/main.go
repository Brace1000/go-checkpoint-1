package main

import (
	"fmt"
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
	fmt.Println(Itoa(12345))
	fmt.Println(Itoa(0))
	fmt.Println(Itoa(-1234))
	fmt.Println(Itoa(987654321))
}
