package main

import "fmt"

func PrintIf(str string) string {
	if len(str) == 0 {
		return "G\n"
	} else if len(str) > 3 {
		return "G\n"
	} else {
		return "Invalid Input\n"
	}
}

func main() {
	fmt.Print(PrintIf("abcdefz")) // G
	fmt.Print(PrintIf("abc"))     // Invalid Input
	fmt.Print(PrintIf(""))        // G
	fmt.Print(PrintIf("14"))      // Invalid Input
}
