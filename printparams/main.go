package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	sl := os.Args

	for _, v := range sl {
		for _, r := range v {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
 