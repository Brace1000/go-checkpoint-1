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

import (
    "github.com/01-edu/go-tests/lib/challenge"
    "github.com/01-edu/go-tests/solutions"
)

func ZipString(s string) string {
    if len(s) == 0 {
        return ""
    }

    var result []rune
    count := make(map[rune]int)
    processed := make(map[rune]bool)

    // Count frequency of each character
    for _, ch := range s {
        count[ch]++
    }

    // Build the result string
    for _, ch := range s {
        if !processed[ch] {
            processed[ch] = true
            freq := count[ch]
            for ; freq > 0; freq /= 10 {
                result = append(result, rune('0'+freq%10))
            }
            result = append(result, ch)
        }
    }

    return string(result)
}

func main() {
    args := []string{
        "aaaa",
        "zzzzzZZZZZZ",
        "",
        "ziiiiipMeee",
        "hhellloTthereYouuunggFelllas",
    }

    for _, arg := range args {
        challenge.Function("ZipString", ZipString, solutions.ZipString, arg)
    }
}
