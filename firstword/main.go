package main

import "fmt"

// FirstWord returns the first word in a given string s
func FirstWord(s string) string {
	first := ""
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			first += string(s[i])
		} else if len(first) > 0 {
			break
		}
	}
	return first + "\n"
}


func main() {
    fmt.Print(FirstWord("hello there"))
    fmt.Print(FirstWord(""))
    fmt.Print(FirstWord("hello   .........  bye"))
}
