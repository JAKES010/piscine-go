package piscine

func Compact(ptr *[]string) int {
	original := *ptr
	compact := make([]string, 0)
	count := 0

	for _, v := range original {
		if v != "" {
			compact = append(compact, v)
			count++
		}
	}

	*ptr = compact
	return count
}
