package main

import "fmt"

func main() {
	variable8 := int8(127)
	variable16 := int16(16383)

	fmt.Println("Приведення типів\n")

	fmt.Printf("variable8         = %-5d = %.16b\n", variable8, variable8)
	fmt.Printf("variable16        = %-5d = %.16b\n", variable16, variable16)
	fmt.Printf("uint16(variable8) = %-5d = %.16b\n", uint16(variable8), uint16(variable8))
	fmt.Printf("uint8(variable16) = %-5d = %.16b\n", uint8(variable16), uint8(variable16))

	// Завдання.
	// 1. Створіть 2 змінні різних типів. Виконайте арифметичні операції. Результат вивести в консоль
	var a int8 = 2
	var b int16 = 2
	suma := int16(a) + b
	diff := b - int16(a)
	prod := b * int16(a)
	div := b / int16(a)
	divv := b % int16(a)
	fmt.Printf("\nСума: %d + %d = %d\n", a, b, suma)
	fmt.Printf("Різниця: %d - %d = %d\n", b, a, diff)
	fmt.Printf("Добуток: %d * %d = %d\n", a, b, prod)
	fmt.Printf("Ділення: %d / %d = %d\n", a, b, div)
	fmt.Printf("Залишок від ділення: %d %% %d = %d\n", b, a, divv)
}
