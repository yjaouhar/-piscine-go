package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb == 3 {
		return nb
	}
	if nb%2 == 0 || nb%3 == 0 {
		return nb + 1
	}
	for i := 5; i*i <= nb; i++ {
		if nb%i == 0 {
			return nb + 1
		}
	}
	return nb
}
