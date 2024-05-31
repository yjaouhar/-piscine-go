package piscine

func PodiumPosition(podium [][]string) [][]string {
	sl := make([][]string, len(podium))
	for i := len(podium) - 1; i >= 0; i-- {
		sl[len(podium)-1-i] = podium[i]
	}
	return sl
}
