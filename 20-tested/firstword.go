package student

func FirstWord(str string) string {
	i := 0
	for i < len(str) && str[i] == ' ' {
		i++
	}
	start := i

	for i < len(str) && str[i] != ' ' {
		i++
	}
	
	word := str[start:i]

	return word + "\n"
}
