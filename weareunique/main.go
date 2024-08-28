package main

import (
	"github.com/01-edu/go-tests/lib/challenge"
	"github.com/01-edu/go-tests/solutions"
)


func WeAreUnique(str1, str2 string) int {
	if str1 == "" && str2 == "" {
		return -1
	}
	map1 := make(map[rune]bool)
	map2 := make(map[rune]bool)

	for _, char := range str1 {
		map1[char] = true
	}
	for _, char := range str2 {
		map2[char] = true
	}
	uniquecount := 0
	for char := range map1 {
		if !map2[char] {
			uniquecount++
		}
	}
	for char := range map2 {
		if !map1[char] {
			uniquecount++
		}
	}
	return uniquecount
}

func main() {
	table := [][]string{
		{"abc", "def"},
		{"hello", "yoall"},
		{"everyone", ""},
		{"hello world", "fam"},
		{"abc", "abc"},
		{"", ""},
		{"pomme", "pomme"},
		{"+265", "265"},
		{"123231", "123231"},
		{"w^p@@j", "w^p@@j"},
		{"26235e5", "4478q92"},
		{"		", "		 "},
		{"AB$%d.52", "eepqdl.52"},
		{"", "eveRyone"},
		{"_55w1se", "55w1se"},
	}
	for _, arg := range table {
		challenge.Function("WeAreUnique", WeAreUnique, solutions.WeAreUnique, arg[0], arg[1])
	}
}