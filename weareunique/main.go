package main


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

