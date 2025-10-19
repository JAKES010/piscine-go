package piscine

func ConcatParams(args []string) string {
	var s string
	lenArgs := len(args)
	for i := 0; i < lenArgs; i++ {
		s += args[i]
		if i < lenArgs-1 {
			s += "\n"
		}
	}
	return s
}
