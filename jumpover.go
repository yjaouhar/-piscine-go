package piscine

import (
	"github.com/01-edu/z01"
)

func JumpOver(str string) string {
	var result string
	for i := 2; i < len(str); i += 3 {
		result += string(str[i])
	}
	if len(result) == 0 {
		z01.PrintRune('\n')
		return "\n"
	} else {
		for _, char := range result {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
		return result
	}
}
