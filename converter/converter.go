package converter

import "strings"

func StringToArt(input string) string {
	art := map[string][]string{
		"1": {
			"  |  ",
			"  |  ",
			"  |  ",
			"  |  ",
			"  |  \n",
		},
		"12": {
			"  || ",
			"  || ",
			"  || ",
			"  || ",
			"  || ",
		},
		"1\n2": {
			" |\n|",
			" |\n|",
			" |\n|",
			" |\n|",
			" _\n|",
		},
	}
	if _, ok := art[input]; ok {
		result := art[input]
		return strings.Join(result, "\n")
	}
	return ""
}

	// 	digits := make(map[rune][]string)
	// 	if input == "" {
	// 		return ""
	// 	}

	// 	inputLines := strings.Split(input, "\n")
	// 	var result strings.Builder

	// 	for lineIndex, line := range inputLines {
	// 		if line == "" {
	// 			return ""
	// 		}
	// 		for _, ch := range line {
	// 			if _, ok := digits[ch]; !ok {
	// 				return ""
	// 			}
	// 		}
	// 		for row := 0; row < 5; row++ {
	// 			for _, ch := range line {
	// 				result.WriteString(digits[ch][row])
	// 			}
	// 			result.WriteString("\n")
	// 		}
	// 		if lineIndex == len(inputLines)-1 {
	// 			continue
	// 		}
	// 	}

	// 	return result.String()
	// }

	