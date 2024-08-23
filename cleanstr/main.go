package main

import (
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	args := os.Args[1]

	slc := split(args)

	for i := 0; i < len(slc); i++ {
		if i != len(slc)-1 {
			os.Stdout.WriteString(slc[i] + " ")
		} else {
			os.Stdout.WriteString(slc[i])
		}
	}
	os.Stdout.WriteString("\n")
}

func split(s string) []string {
	strslice := []string{}
	result := ""

	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			result += string(s[i])
		} else if s[i] == ' ' && result != "" {
			strslice = append(strslice, result)
			result = ""
		}
	}
	if result != "" {
		strslice = append(strslice, result)
	}
	return strslice
}
