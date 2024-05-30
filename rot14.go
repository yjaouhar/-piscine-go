package piscine

import "os"

func Abort(a, b, c, d, e int) int {
	var s int
	 var d int
	v:=len(os.Args)
	s = a + b + c + d + e
	d = s / v
	return d
}
