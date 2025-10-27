package piscine

func PodiumPosition(podium [][]string) [][]string {
	n := len(podium)
	var result [][]string
	for i := n - 1; i >= 0; i-- {
		result = append(result, podium[i])
	}
	return result
}
