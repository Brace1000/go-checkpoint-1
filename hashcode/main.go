
package main

import(
"github.com/01-edu/go-tests/lib/challenge"
"github.com/01-edu/go-tests/solutions"
)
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
func main() {
	table := []string{"Z", "Hi!", "BB198365", "sabito", "14 Avril 1912", "zyx987bca", "		pool-2020", "965truma747", " Mercedes-AMG GT"}
	for _, s := range table {
		challenge.Function("HashCode", HashCode, solutions.HashCode, s)
	}
}