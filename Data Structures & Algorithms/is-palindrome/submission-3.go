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

func normalize(s string) string {
    var chars []byte

    for i := 0; i < len(s); i++ {
        c := s[i]

        if c >= 'A' && c <= 'Z' {
            c += 'a' - 'A'
        }

        if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
            chars = append(chars, c)
        }
    }

    return string(chars)
}
