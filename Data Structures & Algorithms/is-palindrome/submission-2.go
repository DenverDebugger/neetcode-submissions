func isPalindrome(s string) bool {
	ns := normalize(s)

	p1, p2 := 0, len(ns) -1

	for p1 < p2 {
		if ns[p1] != ns[p2] {
			return false
		}

		p1++
		p2--
	}

	return true
}

func normalize(s string) []byte {
	chars := []byte{}

	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsNumber(c) {
			chars = append(chars, byte(unicode.ToLower(c)))
		}
	}
	return chars
}
