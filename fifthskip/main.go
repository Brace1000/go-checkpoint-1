// package main

// import "fmt"

// func FifthAndSkip(str string) string {
// 	if len(str) == 0 {
// 		return "\n"
// 	}
// 	if len(str) < 5 {
// 		return "Invalid Input\n"
// 	}

// 	result := make([]byte, 0)
// 	count := 0
// 	chunk := 0

// 	for i := 0; i < len(str); i++ {
// 		if str[i] == ' ' {
// 			continue
// 		}

// 		if count < 5 {
// 			result = append(result, str[i])
// 			count++
// 		} else {
// 			count = 0
// 			chunk++
// 			if chunk > 0 {
// 				result = append(result, ' ')
// 			}
// 			result = append(result, str[i])
// 			count++
// 		}
// 	}

// 	return string(result) + "\n"
// }

//	func main() {
//		fmt.Print(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
//		fmt.Print(FifthAndSkip("This is a short sentence"))
//		fmt.Print(FifthAndSkip("1234"))
//	}
package main

import "fmt"

func FifthAndSkip(str string) string {
	if len(str) == 0 {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Input\n"
	}

	result := make([]byte, 0)
	count := 0
	chunk := 0

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue
		}
		if count < 5 {
			result = append(result, str[i])
			count++
		} else {
			count = 0
			chunk++
			if chunk > 0 {
				result = append(result, ' ')
			}
			result = append(result, str[i])
			count++
		}
	}

	return string(result) + "\n"
}

func main() {
	fmt.Print(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
	fmt.Print(FifthAndSkip("This is a short sentence"))
	fmt.Print(FifthAndSkip("1234"))
}
