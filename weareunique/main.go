// package main

// import "fmt"

// func WeAreUnique(s1, s2 string) int {
// 	uniquechars := make(map[rune]int) // map to store the count of the characters

// 	if s1 == "" && s2 == "" {
// 		return -1
// 	}
// 	for _, char := range s1 {
// 		uniquechars[char]++
// 	}
// 	for _, char := range s2 {
// 		uniquechars[char]++
// 	}
// 	uniquecount := 0
// 	for _, val := range uniquechars {
// 		if val == 1 {
// 			uniquecount++
// 		}
// 	}
// 	return uniquecount
// }

//	func main() {
//		fmt.Println(WeAreUnique("foo", "boo"))
//		fmt.Println(WeAreUnique("", ""))
//		fmt.Println(WeAreUnique("abc", "def"))
//	}
package main

import "fmt"

func WeAreUnique(s1, s2 string) int {
	uniquechars := make(map[rune]int)
	for _, char := range s1 {
		uniquechars[char]++
	}
	for _, char := range s2 {
		uniquechars[char]++
	}
	uniwuecount := 0
	for _, val := range uniquechars {
		if val == 1 {
			uniwuecount++
		}
	}
	return uniwuecount
}

func main() {
	fmt.Println(WeAreUnique("foo", "boo"))
	fmt.Println(WeAreUnique("", ""))
	fmt.Println(WeAreUnique("abc", "def"))
}
