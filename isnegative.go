package main

import "github.com/01-edu/z01"

func main() {
	IsNigative(1)
	IsNigative(0)
	IsNigative(-1)
}

func IsNigative(nb int) {
	if nb <= 0 {
		z01.PrintRune('T')
		z01.PrintRune('\n')
	} else {
		z01.PrintRune('F')
		z01.PrintRune('\n')
	}
}
