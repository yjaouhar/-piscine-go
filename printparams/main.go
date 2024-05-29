package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	sl := os.Args

	for i := 1; i < len(sl); i++ {
		arg := sl[i]
		for _, r := range arg {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}






