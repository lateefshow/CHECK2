package student

func WordAnatomy2(initialWord string, prefixArray, suffixArray []string) string {
	var matchedPrefix, matchedSuffix string

	for _, prefix := range prefixArray {
		if len(initialWord) >= len(prefix) && initialWord[:len(prefix)] == prefix {
			matchedPrefix = prefix
			break
		}
	}
	for _, suffix := range suffixArray {
		if len(initialWord) >= len(suffix) && initialWord[len(initialWord)-len(suffix):] == suffix {
			matchedSuffix = suffix
			break
		}
	}

	return "prefix: " + matchedPrefix + ", suffix: " + matchedSuffix
}
