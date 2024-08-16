// package main

// import (
// 	"os"

// 	"github.com/01-edu/z01"
// )

// func main() {
// 	if len(os.Args) != 2 {
// 		return
// 	}
// 	word := ""
// 	arrStr := []string{}
// 	s := os.Args[1]

// 	for _, ch := range s {
// 		if ch == ' ' {
// 			if word == "" {
// 				// Skip consecutive spaces
// 				continue
// 			} else {
// 				// Add the word to the array and reset the word
// 				arrStr = append(arrStr, word)
// 				word = ""
// 			}
// 		} else {
// 			// Append the character to the current word
// 			word += string(ch)
// 		}
// 	}

// 	// Append the last word if it's not empty
// 	if word != "" {
// 		arrStr = append(arrStr, word)
// 	}

// 	// Print each word followed by three spaces except for the last word
// 	for i, strWord := range arrStr {
// 		printString(strWord)

// 		if i < len(arrStr)-1 {
// 			printString("   ")
// 		}
// 	}
// 	z01.PrintRune('\n')
// }

// func printString(s string) {
// 	for _, ch := range s {
// 		z01.PrintRune(ch)
// 	}
// }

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
	word := ""
	arrstr := []string{}

	for _, ch := range s {
		if ch == ' ' {
			if word == "" {
				continue
			} else {
				arrstr = append(arrstr, word)
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	if word != "" {
		arrstr = append(arrstr, word)
	}

	for i, ch := range arrstr {
		printString(ch)

		if i < len(arrstr)-1 {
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
