package main

func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' { // Check if the character is not between '0' and '9'
			return false
		}
	}
	return true
}
