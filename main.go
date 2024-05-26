package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	n := []rune(os.Args[0])
	for i := 2; i < len(n); i++ {
		z01.PrintRune(n[i])
	}
	z01.PrintRune('\n')
}
