package main

import "fmt"

// Capitalize function capitalizes the first letter of each word and lowercases the rest
func Capitalize(s string) string {
	result := ""
	capitalizeNext := true

	for _, r := range s {
		if isAlphanumeric(r) {
			if capitalizeNext {
				// Capitalize the first letter of the word
				if r >= 'a' && r <= 'z' {
					result += string(r - 32) // Convert lowercase to uppercase
				} else {
					result += string(r)
				}
				capitalizeNext = false
			} else {
				// Lowercase the rest of the letters
				if r >= 'A' && r <= 'Z' {
					result += string(r + 32) // Convert uppercase to lowercase
				} else {
					result += string(r)
				}
			}
		} else {
			// Non-alphanumeric characters
			result += string(r)
			capitalizeNext = true
		}
	}

	return result
}

// isAlphanumeric checks if a rune is an alphabetical character or a digit
func isAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func main() {
	fmt.Println(Capitalize("Hello! How are you? How+are+things+4you?"))
}
