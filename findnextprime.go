package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb == 3 {
		return 3
	}
	if nb%2 == 0 || nb%3 == 0 {
		nb++
	}
	for i := 5; i*i <= nb; i++ {
		if nb%i == 0 {
			nb += 2
		}
	}
	return nb
}
