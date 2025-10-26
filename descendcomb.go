package piscine

func DescendComb() {
	for i := 99; i > 0; i-- {
		for j := i - 1; j >= 0; j-- {
			if i < 10 {
				print('0')
			}
			print(i)
			print(' ')
			if j < 10 {
				print('0')
			}
			print(j)
			if i > 1 || j > 0 {
				print(", ")
			}
		}
	}
}
