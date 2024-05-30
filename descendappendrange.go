package piscine

func DescendAppendRange(max, min int) []int {
	var sl []int
	if max > min {
		for i := max; i > min; i-- {
			sl = append(sl, i)
		}
		return sl

	} else {
		return nil
	}
}
