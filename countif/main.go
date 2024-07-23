package main

import "fmt"

func CountIf(f func(string) bool, tab []string) int {

	count := 0
	for _, char := range tab{
		if f(char){
			count ++
		}
	}
   return count

}
func IsNumeric( s string) bool {
	if len(s)== 0 {
		return false
	}
    for _, char := range s{
        if char < '0' || char > '9'{
			return false
		}
	}
	return true
}
func main() {
	tab1 := []string{"Hello", "how", "are", "you"}
	tab2 := []string{"This", "1", "is", "4", "you"}
	answer1 := CountIf(IsNumeric, tab1)
	answer2 := CountIf(IsNumeric, tab2)
	fmt.Println(answer1) // 0
	fmt.Println(answer2) // 2
}
