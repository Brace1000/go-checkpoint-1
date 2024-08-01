package main

import (
	"fmt"
)

func ConcatAlternate(slice1, slice2 []int) []int {
	len1, len2 := len(slice1), len(slice2)
	result := make([]int, 0, len1 + len2)
	
	// Determine the minimum length for alternating
	minLen := len1
	if len2 < minLen {
		minLen = len2
	}
	
	// Alternate elements from both slices
	for i := 0; i < minLen; i++ {
		result = append(result, slice1[i], slice2[i])
	}
	
	// Append the remaining elements from the longer slice
	if len1 > len2 {
		result = append(result, slice1[minLen:]...)
	} else {
		result = append(result, slice2[minLen:]...)
	}
	
	return result
}

func main() {
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6}))          // [1 4 2 5 3 6]
	fmt.Println(ConcatAlternate([]int{2, 4, 6, 8, 10}, []int{1, 3, 5, 7, 9, 11})) // [2 1 4 3 6 5 8 7 10 9 11]
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9})) // [1 4 2 5 3 6 7 8 9]
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{})) // [1 2 3]
}
