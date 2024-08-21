// // package main

// // import (
// // 	"fmt"
// // )

// // func HashCode(dec string) string {
// // 	size := len(dec)
// // 	hashed := make([]rune, size)
// // 	for i, char := range dec {
// // 		newChar := (int(char) + size) % 127
// // 		if newChar < 33 { // Ensure the result falls within the printable ASCII range
// // 			newChar += 33
// // 		}
// // 		hashed[i] = rune(newChar)
// // 	}
// // 	return string(hashed)
// // }

// //	func main() {
// //		fmt.Println(HashCode("A"))           // B
// //		fmt.Println(HashCode("AB"))          // CD
// //		fmt.Println(HashCode("BAC"))         // EDF
// //		fmt.Println(HashCode("Hello World")) // Spwwz+bz}wo
// //	}
// package main

// import "fmt"

// func HashCode(dec string) string {
// 	size := len(dec)
// 	hashed := make([]rune, size)
// 	for i, ch := range dec {
// 		newchar := (int(ch) + size) % 126
// 		if newchar < 33 {
// 			newchar += 33
// 		}
// 		hashed[i] = rune(newchar)
// 	}

// 	return string(hashed)
// }

//	func main() {
//		fmt.Println(HashCode("A"))           // B
//		fmt.Println(HashCode("AB"))          // CD
//		fmt.Println(HashCode("BAC"))         // EDF
//		fmt.Println(HashCode("Hello World")) // Spwwz+bz}wo
//	}
package main

func HashCode(dec string) string {
	size := len(dec)
	hashed := make([]rune, size)
	for i, char := range dec {
		newchar := (int(char) + size) % 127
		if newchar < 33 {
			newchar += 33
		}
		hashed[i] = rune(newchar)
	}
	return string(hashed)
}
