package main

import "fmt"

func JumpOver(str string) string {
	if len(str) == 0 {
		return "\n"
	}
	result := ""
	for i := 2; i < len(str); i += 3 {
		result += string(str[i])
	}
	if result == "" {
		return "\n"
	}

	return result + "\n"
}
func main() {
	fmt.Print(JumpOver("1010101010")) // 101
	fmt.Print(JumpOver(""))           // newline
	fmt.Print(JumpOver("t w e l v e")) // w v
	fmt.Print(JumpOver("12"))          // newline
}