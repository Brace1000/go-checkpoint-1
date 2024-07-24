package main

import "fmt"

func CountNegative(numbers []int) int {
	count := 0

	for _, num := range numbers {
		if num < 0 {
			count++
		}
	}

	return count
}

func main() {
	fmt.Println(CountNegative([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}))     // Output: 0
	fmt.Println(CountNegative([]int{-1, -2, -3, -4, -5, -6, -7, -8, -9, -10})) // Output: 10
	fmt.Println(CountNegative([]int{}))                                   // Output: 0
	fmt.Println(CountNegative([]int{-1, 2, 0, -3}))                       // Output: 2
}
