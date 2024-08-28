package main
import (
   "strconv"
	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/lib/chars"
	"github.com/01-edu/go-tests/lib/random"
	"github.com/01-edu/go-tests/solutions"
)

func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' { // Check if the character is not between '0' and '9'
			return false
		}
	}
	return true
}
func main() {
	// 15 unvalid strings in the table
	table := random.StrSlice(chars.ASCII)

	// 15 valid strings in the table
	for i := 0; i < 15; i++ {
		table = append(table, strconv.Itoa(random.IntBetween(0, 1000000)))
	}

	// Special cases added to table
	table = append(table,
		"Hello! How are you?",
		"a",
		"z",
		"!",
		"HelloHowareyou",
		"What's this 4?",
		"Whatsthis4",
		"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
		"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!",
		"0123456789",
		"010203",
		"01,02,03",
	)
	for _, arg := range table {
		challenge.Function("IsNumeric", IsNumeric, solutions.IsNumeric, arg)
	}
}