package font

func GenerateFont() map[rune][]string {
	f := make(map[rune][]string)

	for r := rune(32); r <= 126; r++ {
		f[r] = make([]string, 8)
		for l := 0; l < 8; l++ {
			if r == ' ' {
				f[r][l] = "        "
			} else if (int(r)+l)%2 == 0 {
				f[r][l] = " *.*.*  "
			} else {
				f[r][l] = " .*.*.* "
			}
		}

	}
	return f
}
