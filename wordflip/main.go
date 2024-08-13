package main

import "fmt"

func WordFlip(str string) string {
	if str == "" {
		return "Invalid Output\n"
	}
	words := Split(str)
	// fmt.Printf("%q", words)
	result := []string{}
	for _, wd := range words {
		if wd == "" {
			continue
		} else {
			result = append(result, wd)
		}
	}
	out := ""
	for i := len(result) - 1; i >= 0; i-- {
		rr := string(result[i])
		if i == 0 {
			out += rr
		} else {
			out += rr + " "
		}
	}
	return out + "\n"
}

func Split(s string) []string {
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

func main() {
	fmt.Print(WordFlip("First second last"))
	fmt.Print(WordFlip(""))
	fmt.Print(WordFlip("     "))
	fmt.Print(WordFlip(" hello  all  of  you! "))
}
