// package main

// import (
// 	"fmt"
// )

// func CamelToSnakeCase(s string) string {
// 	// Check if the string is empty
// 	if s == "" {
// 		return ""
// 	}

// 	// Check if the string contains invalid characters or improper camelCase
// 	for i := 0; i < len(s); i++ {
// 		if (s[i] < 'A' || s[i] > 'Z') && (s[i] < 'a' || s[i] > 'z') {
// 			return s
// 		}
// 		if i > 0 && s[i-1] >= 'A' && s[i-1] <= 'Z' && s[i] >= 'A' && s[i] <= 'Z' {
// 			return s
// 		}
// 	}

// 	// Convert camelCase to snake_case
// 	var result []byte
// 	for i := 0; i < len(s); i++ {
// 		if s[i] >= 'A' && s[i] <= 'Z' {
// 			if i > 0 {
// 				result = append(result, '_')
// 			}
// 			result = append(result, s[i]+'a'-'A')
// 		} else {
// 			result = append(result, s[i])
// 		}
// 	}

// 	return string(result)
// }

//	func main() {
//		fmt.Println(CamelToSnakeCase("HelloWorld"))
//		fmt.Println(CamelToSnakeCase("helloWorld"))
//		fmt.Println(CamelToSnakeCase("camelCase"))
//		fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
//		fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
//		fmt.Println(CamelToSnakeCase("hey2"))
//	}
package main

import "fmt"

func CamelToSnakeCase(s string) string {
	if s == "" {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' && s[i] < 'a' || s[i] > 'z' {
			return s
		}
		if i > 0 && s[i-1] >= 'A' && s[i-1] <= 'Z' && s[i] >= 'A' && s[i] <= 'Z' {
			return s
		}
	}
	var result []byte
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, s[i]+'a'-'A')
		} else {
			result = append(result, s[i])
		}
	}
	return string(result)
}

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
