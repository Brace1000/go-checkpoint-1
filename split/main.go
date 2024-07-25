package main

func Split(s string) []string {
	strslice := []string{}
	result := ""

	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			result += string(s[i])
		} else if s[i] == ' ' && result != "" {
			strslice = append(strslice, result)
			result = ""
		}
	}
	if result != "" {
		strslice = append(strslice, result)
	}
	return strslice
}
