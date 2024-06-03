package piscine

func FindNextPrime(nb int) int {
	t := 0
	if nb > 0 {
		if nb%2 == 0 || nb%3 == 0 {
			t += nb + 1
		} else {
			t += nb
		}
	}
	return t
}
