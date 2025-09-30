package main

//Импорт нескольких пакетов
import (
	"fmt"
	"math"
)

func main() {
	var defaultFloat float32
	var defaultDouble float64 = 5.5

	fmt.Println("defaultfloat       = ", defaultFloat)
	fmt.Printf("defaultDouble (%T) = %f\n\n", defaultDouble, defaultDouble)

	fmt.Println("MAX float32        = ", math.MaxFloat32)
	fmt.Println("MIN float32        = ", math.SmallestNonzeroFloat32, "\n")

	fmt.Println("MAX float64        = ", math.MaxFloat64)
	fmt.Println("MIN float64        = ", math.SmallestNonzeroFloat64, "\n")

	// Завдання.
	// 1. Створіть змінні різних типів, використовуючи короткий запис та ініціалізацію за замовчуванням. Результат вивести в консоль
	var i8 int8
	var i16 int16
	in8 := int8(12)
	in16 := int16(32)

	fmt.Println("Змінні з ініціалізацією за замовчуванням:")
	fmt.Printf("i8  = %d (%T)\n", i8, i8)
	fmt.Printf("i16 = %d (%T)\n", i16, i16)
	fmt.Println("Змінні з коротким записом:")
	fmt.Printf("in8  = %d (%T)\n", in8, in8)
	fmt.Printf("in16 = %d (%T)\n", in16, in16)
}
