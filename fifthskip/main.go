// package main

// import "fmt"

// func FifthAndSkip(str string) string {
// 	if len(str) == 0 {
// 		return "\n"
// 	}
// 	if len(str) < 5 {
// 		return "Invalid Input\n"
// 	}

// 	result := make([]byte, 0)
// 	count := 0
// 	chunk := 0

// 	for i := 0; i < len(str); i++ {
// 		if str[i] == ' ' {
// 			continue
// 		}

// 		if count < 5 {
// 			result = append(result, str[i])
// 			count++
// 		} else {
// 			count = 0
// 			chunk++
// 			if chunk > 0 {
// 				result = append(result, ' ')
// 			}
// 			result = append(result, str[i])
// 			count++
// 		}
// 	}

// 	return string(result) + "\n"
// }

//	func main() {
//		fmt.Print(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
//		fmt.Print(FifthAndSkip("This is a short sentence"))
//		fmt.Print(FifthAndSkip("1234"))
//	}
package main

import (
	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/solutions"
)

func FifthAndSkip(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Input\n"
	}

	result := ""
	count := 0

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			count++
		}

		if count == 5 {
			result += string(str[i]) + " "
			count = 0
			if i+1 < len(str) { // Check if there are more characters to skip
				i++ // Skip the sixth character
			}
		} else {
			result += string(str[i])
		}
	}

	// Ensure the result ends with a newline
	return result + "\n"
}

func main() {
	table := []string{"1234556789", "e 5£ @ 8* 7 =56 ;", "QKplq%QSw", "", "hello \\! n4ght cr3a8ure7 ", "Kimetsu no Yaiba", "8595485-52", "-552", "w58tw7474abc", "Po65 4o"}
	for _, s := range table {
		challenge.Function("FifthAndSkip", FifthAndSkip, solutions.FifthAndSkip, s)
	}
}
