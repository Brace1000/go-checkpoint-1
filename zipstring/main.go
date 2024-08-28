package main

import (
	
	"strconv"
	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/solutions"
)

func ZipString(s string) string {
	if len(s) == 0 {
		return ""
	}

	result := ""
	count := 1
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			count++
		} else {
			result += strconv.Itoa(count) + string(s[i-1])
			count = 1
		}
	}
	result += strconv.Itoa(count) + string(s[len(s)-1])
	return result
}
func main() {
	args := []string{
		"aaaa",
		"zzzzzZZZZZZ",
		"",
		"ziiiiipMeee",
		"hhellloTthereYouuunggFelllas",
	}

	for _, arg := range args {
		challenge.Function("ZipString", ZipString, solutions.ZipString, arg)
	}
}

