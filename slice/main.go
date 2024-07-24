package main

import "fmt"

func Slice(a []string, nbrs ...int) []string {
	if len(nbrs) == 0 || len(a) == 0 {
		return nil
	}

	start, end := nbrs[0], len(a)
	if len(nbrs) > 1 {
		end = nbrs[1]
	}

	if start < 0 {
		start += len(a)
	}
	if end < 0 {
		end += len(a)
	}

	if start < 0 || start >= len(a) || start >= end || end > len(a) {
		return nil
	}

	return a[start:end]
}

func main() {
	a := []string{"coding", "algorithm", "ascii", "package", "golang"}
	fmt.Printf("%#v\n", Slice(a, 1))
	fmt.Printf("%#v\n", Slice(a, 2, 4))
	fmt.Printf("%#v\n", Slice(a, -3))
	fmt.Printf("%#v\n", Slice(a, -2, -1))
	fmt.Printf("%#v\n", Slice(a, 2, 0))
}
