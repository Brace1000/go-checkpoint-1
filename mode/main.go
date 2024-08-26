package main

import (
	"fmt"
)


func FindMode(values []int) int {
	
	// Map to count occurrences of each number
	Map1:= make(map[int]int)

	// Variables to track the mode and the highest frequency count
	mode := values[0]
	max := 0

	// Counting occurrences of each number
	for _, value := range values {
		Map1[value]++
		if Map1[value] > max {
			max = Map1[value]
			mode = value
		}
	}

	return mode
}

func main() {
	// Example usage
	values := []int{4, 1, 2, 2, 3, 3, 3,3, 5, 5, 5, 5}
	mode := FindMode(values)
	fmt.Println( mode) 
}
// package main

// import (
// 	"fmt"
// )

// // Function to find the mode(s) of a slice of integers
// func FindModes(values []int) []int {
// 	if len(values) == 0 {
// 		return []int{} // Return an empty slice if the input slice is empty
// 	}

// 	// Map to count occurrences of each number
// 	frequencyMap := make(map[int]int)

// 	// Variables to track the highest frequency count
// 	maxCount := 0

// 	// Counting occurrences of each number
// 	for _, value := range values {
// 		frequencyMap[value]++
// 		if frequencyMap[value] > maxCount {
// 			maxCount = frequencyMap[value]
// 		}
// 	}

// 	// Collecting all values that have the maximum frequency
// 	modes := []int{}
// 	for value, count := range frequencyMap {
// 		if count == maxCount {
// 			modes = append(modes, value)
// 		}
// 	}

// 	return modes
// }

// func main() {
// 	// Example usage
// 	values := []int{4, 1, 2, 2, 3, 3, 3, 5, 5, 5, 5, 1, 1, 1}
// 	modes := FindModes(values)
// 	fmt.Printf("The mode(s) is/are: %v\n", modes) // Output: The mode(s) is/are: [1 5]
// }
