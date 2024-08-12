package main

import (
	"fmt"
)

func IsCapitalized(s string) bool {
	if len(s) == 0 {
		return false
	}

	inWord := false
	for i := 0; i < len(s); i++ {
		char := s[i]

		if char >= 'A' && char <= 'Z' {
			// Character is an uppercase letter
			if !inWord {
				inWord = true
			}
		} else if char >= 'a' && char <= 'z' {
			// Character is a lowercase letter
			if !inWord {
				return false
			}
			// Continue if in a word
		} else {
			// Non-alphabetic character or whitespace
			inWord = false
		}
	}

	return true
}

func main() {
	fmt.Println(IsCapitalized("Hello! How are you?")) // false
	fmt.Println(IsCapitalized("Hello How Are You"))   // true
	fmt.Println(IsCapitalized("Whats 4this 100K?"))   // true
	fmt.Println(IsCapitalized("Whatsthis4"))          // true
	fmt.Println(IsCapitalized("!!!!Whatsthis4"))      // true
	fmt.Println(IsCapitalized(""))                    // false
}

// package main

// import "fmt"

// func IsCapitalized(s string) bool {
// 	if len(s) == 0 {
// 		return false
// 	}
// 	inword := false
// 	for i := 0; i < len(s); i++ {
// 		char := s[i]
// 		if char >= 'A' && char <= 'Z' {
// 			if !inword {
// 				inword = true
// 			}
// 		} else if char >= 'a' && char <= 'z' {
// 			if !inword {
// 				return false
// 			}
// 		} else {
// 			inword = false
// 		}

// 	}
// 	return true
// }

// func main() {
// 	fmt.Println(IsCapitalized("Hello! How are you?")) // false
// 	fmt.Println(IsCapitalized("Hello How Are You"))   // true
// 	fmt.Println(IsCapitalized("Whats 4this 100K?"))   // true
// 	fmt.Println(IsCapitalized("Whatsthis4"))          // true
// 	fmt.Println(IsCapitalized("!!!!Whatsthis4"))      // true
// 	fmt.Println(IsCapitalized(""))                    // false
// }
