package main


func FifthAndSkip(str string) string {
	if len(str) == 0 {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Input\n"
	}

	

	count := 0
	result := ""
	
	for _, ch := range str{
		if ch == ' '{
			continue
		}
		count ++
		if count == 6{
			result += " "
			count = 0
		}else{
			result += string(ch)
		}
	}
	return result+"\n"
}

