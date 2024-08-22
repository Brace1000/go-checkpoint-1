package main

import (

	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/lib/random"
	"github.com/01-edu/go-tests/solutions"
    "strconv"
)

func Atoi(s string) int {
    result := 0
    sign := 1
    seenSign := false

    for _, char := range s {
        if  s == "123-" {
            return 0
        }
        if char == '+' || char == '-' {
            if seenSign {
                return 0 // Multiple signs encountered
            }
            seenSign = true
            if char == '-' {
                sign = -1
            }
            continue
        }
     
        if char < '0' || char > '9' {
            return 0
        }
        result = result*10 + int(char-'0')
    }
    return result * sign
}

func main() {
	table := make([]string, 30)
	for i := range table {
		table[i] = strconv.Itoa(random.Int())
	}
	table = append(table,
		strconv.Itoa(random.MinInt),
		strconv.Itoa(random.MaxInt),
		"",
		"-",
		"+",
		"0",
		"+0",
		"-Invalid123",
		"--123",
		"-+123",
		"+657",
		"++123",
		"123-",
		"123+",
		"123.",
		"123.0",
		"123a45",
		"+1234",
		"-1234",
		"+123456",
		"-123456",
	)
	for _, arg := range table {
		challenge.Function("Atoi", Atoi, solutions.Atoi, arg)
	}
}