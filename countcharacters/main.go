package main

import "fmt"

func CountChar(str string, c rune) int {
     count := 0
	for _, r := range str {
		if r == c {
			count ++
		}

	}
	return count

}

func main() {
	fmt.Println(CountChar("Hello World", 'l'))   // 3
	fmt.Println(CountChar("5 balloons", '5'))    // 0
	fmt.Println(CountChar("   ", ' '))           // 3
	fmt.Println(CountChar("The 7 deadly sins", '7')) // 1
}