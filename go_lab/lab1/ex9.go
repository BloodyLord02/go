package main

import "fmt"

func main() {
	var first, second bool
	var third bool = true
	fourth := !third
	var fifth = true

	fmt.Println("first  = ", first) // false
	//first змінна без інаціалізації, тому вона має значення false за замовчуванням
	fmt.Println("second = ", second) // false
	//second змінна без інаціалізації, тому вона має значення false за замовчуванням
	fmt.Println("third  = ", third) // true
	//third присвоєно true
	fmt.Println("fourth = ", fourth) // false
	//foirth заперечення !third
	fmt.Println("fifth  = ", fifth, "\n") // true
	//fifth присвоєно true

	fmt.Println("!true  = ", !true)        // false
	fmt.Println("!false = ", !false, "\n") // true
	// ! зміннює істинність на протилежну

	fmt.Println("true && true   = ", true && true)         // true
	fmt.Println("true && false  = ", true && false)        // false
	fmt.Println("false && false = ", false && false, "\n") // false
	//&& повертає true якщо оюидва true

	fmt.Println("true || true   = ", true || true)         // true
	fmt.Println("true || false  = ", true || false)        // true
	fmt.Println("false || false = ", false || false, "\n") // false
	//|| повертає true якщо хоча б один true

	fmt.Println("2 < 3  = ", 2 < 3) // true
	// Порівняння вірне, бо 2 менше 3
	fmt.Println("2 > 3  = ", 2 > 3) // false
	// Порівняння невірне, бо 2 не більше 3
	fmt.Println("3 < 3  = ", 3 < 3) // false
	// Порівняння невірне, бо 3 не менше 3
	fmt.Println("3 <= 3 = ", 3 <= 3) // true
	// Порівняння вірне, бо 3 менше або дорівнює 3
	fmt.Println("3 > 3  = ", 3 > 3) // false
	//Порівняння невірне, бо 3 не більше 3
	fmt.Println("3 >= 3 = ", 3 >= 3) // true
	// Порівняння вірне, бо 3 більше або дорівнює 3
	fmt.Println("2 == 3 = ", 2 == 3) // false
	// Порівняння невірне, бо 2 не дорівнює 3
	fmt.Println("3 == 3 = ", 3 == 3) // true
	// Порівняння вірне, бо 3 дорівнює 3
	fmt.Println("2 != 3 = ", 2 != 3) // true
	// Порівняння вірне, бо 2 не дорівнює 3
	fmt.Println("3 != 3 = ", 3 != 3, "\n") // false
	// Порівняння невірне, бо 3 дорівнює 3

	// Завдання.
	// 1. Пояснити результати операцій
}
