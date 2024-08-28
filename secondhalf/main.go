package main

import(

	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/solutions"
)

func SecondHalf(slice []int) []int {
	var result []int
	start := len(slice) / 2

	for i := start; i < len(slice); i++ {
		result = append(result, slice[i])
	}
	return result
}
func main() {
	args := [][]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
		{},
		{10, 20, 30, 40},
		{1, 2, 3},
	}
	for _, arg := range args {
		challenge.Function("SecondHalf", solutions.SecondHalf, SecondHalf, arg)
	}
}
