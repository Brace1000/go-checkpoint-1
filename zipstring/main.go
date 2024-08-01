// package main

// import "fmt"

// func ZipString(s string) string {
// 	counts := make(map[rune]int)
// 	var result []rune
// 	seen := make(map[rune]bool)

//		for _, char := range s {
//			counts[char]++
//		}
//		for _, char := range s {
//			if !seen[char] {
//				result = append(result, rune('0'+counts[char]), char)
//				seen[char] = true
//			}
//		}
//		return string(result)
//	}
//
//	func main() {
//		fmt.Println(ZipString("YouuungFellllas"))
//		fmt.Println(ZipString("Thee quuick browwn fox juumps over the laaazy dog"))
//		fmt.Println(ZipString("Helloo Therre!"))
//	}
package main

import "fmt"

func ZipString(s string) string {
	count := make(map[rune]int)
	seen := make(map[rune]bool)
	var result []rune

	for _, ch := range s {
		count[ch]++
	}
	for _, ch := range s {
		if !seen[ch] {
			result = append(result, rune('0'+count[ch]), ch)
		}
	}
	return string(result)
}

func main() {
	fmt.Println(ZipString("YouuungFellllas"))
	fmt.Println(ZipString("Thee quuick browwn fox juumps over the laaazy dog"))
	fmt.Println(ZipString("Helloo Therre!"))
}
