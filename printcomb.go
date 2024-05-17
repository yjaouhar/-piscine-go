package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '8'; j++ {
			for k := '0'; k <= '9'; k++ {
				for h := '1'; h <= '9'; h++ {
					z01.PrintRune(i)
					z01.PrintRune(j)
                    z01.PrintRune(' ')
					z01.PrintRune(k)
					z01.PrintRune(h)
                    z01.PrintRune(',')
                    z01.PrintRune(' ')
                  
				}
			}
		}
	}
  z01.PrintRune('\n')
}
