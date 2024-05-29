package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	sl := os.Args
	for i := 1; i < len(sl); i++ {
		d := sl[i]
		for _, v := range d {
			if v >= 48 && v <= 57 {
				z01.PrintRune(v )
				z01.PrintRune('\n')
			}
		}
	}

	for i := 1; i < len(sl); i++ {
		d := sl[i]
		for _, v := range d {
			if v >= 65 && v <= 90 {
				z01.PrintRune(v)
				z01.PrintRune('\n')
			}
		}

	}
	for i := 1; i < len(sl); i++ {
		d := sl[i]
		for _, v := range d {
			if v >= 97 && v <= 122 {
				z01.PrintRune(v)
				z01.PrintRune('\n')
			}
		}

	}
}
