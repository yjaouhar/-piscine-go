package piscine

f+func UltimateDivMod(y *int, a *int, b *int) {
 	*y = *a
 	*a = *a / *b
 	*b = *y % *b
}
