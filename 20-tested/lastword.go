package student

func LastWord(str string) string {
	end := len(str)
	for end > 0 && str[end-1] == ' ' {
		end--
	}
	start := end
	for start > 0 && str[start-1] != ' ' {
		start--
	}
	return str[start:end] + "\n"
}
