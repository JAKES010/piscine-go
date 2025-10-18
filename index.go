package piscine

func Index(s string, toFind string) int {
	lenS := 0
	for range s {
		lenS++
	}

	lenFind := 0
	for range toFind {
		lenFind++
	}

	if lenFind == 0 {
		return 0
	}

	for i := 0; i <= lenS-lenFind; i++ {
		match := true
		for j := 0; j < lenFind; j++ {
			if s[i+j] != toFind[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}

	return -1
}
