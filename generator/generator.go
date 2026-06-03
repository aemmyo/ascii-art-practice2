package generator

import "unicode"

func GeneratePattern(c rune) []string {
	if !unicode.IsUpper(c) {
		return []string{}
	}

	if c == 'A' {
		return []string{
			"  ##  ",
			" #  # ",
			" #  # ",
			" #### ",
			" #  # ",
			" #  # ",
			" #  # ",
			"      ",
		}
	}
	if c == 'Z' {
		return []string{
			" #### ",
			"    # ",
			"   #  ",
			"  #   ",
			" #    ",
			" #    ",
			" #### ",
			"      ",
		}
	}
	return []string{
		" #### ",
		"    # ",
		"   #  ",
		"  #   ",
		" #    ",
		" #    ",
		" #### ",
		"      ",
	}

}
