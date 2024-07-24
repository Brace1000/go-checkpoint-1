package main

import "fmt"

func SecondHalf(slice []int) []int {
    length := len(slice)
    if length == 0 {
        return []int{} // return an empty slice if input slice is empty
    }
    
    start := length / 2 // starting index for the second half
    end := length // ending index for the second half
    
    return slice[start:end]
}
func main() {
	fmt.Println(SecondHalf([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}))
	fmt.Println(SecondHalf([]int{1, 2, 3}))
}
