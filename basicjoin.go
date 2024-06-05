package piscine

func BasicJoin(elems []string) string {
	t := ""
	sl := []string(elems)
	for _, v := range sl {
		t += string(v)
	}
	return t
}
