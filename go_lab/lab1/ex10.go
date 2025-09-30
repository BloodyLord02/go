package main

import "fmt"

func main() {
	var chartype int8 = 'R'

	fmt.Printf("Code '%c' - %d\n", chartype, chartype)

	// Завдання.
	// 1. Вивести українську літеру 'Ї'
	// 2. Пояснити призначення типу "rune"
	var ii rune = 'Ї'
	fmt.Printf("Літера '%c' - %d\n", ii, ii)
	//rune- використовується для зберігання одного Unicode символу (32 біти)
}
