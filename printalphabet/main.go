package main

import "github.com/01-edu/z01"

func main() {
	sl := []string(os.args)
	for i := 2; i < len(sl); i++ {
		z01.PrintRune(rune(i))
	}
}
