package main

import "fmt"

func main() {
	combinations := ""

	for i := 9; i >= 0; i-- {
		for j := i - 1; j >= 0; j-- {
			for k := j - 1; k >= 0; k-- {
				if len(combinations) > 0 {
					combinations += ", "
				}
				combinations += string('0'+i) + string('0'+j) + string('0'+k)
			}
		}
	}

	fmt.Println(combinations)
}
