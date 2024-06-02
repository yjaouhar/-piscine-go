package piscine

func IsPrime(nb int) bool {
	if nb > 1 {
		for i := 2; i < nb; i++ {
			if nb%i == 0 && nb != i {
				return false
			}
		}
	}
	return false
}
