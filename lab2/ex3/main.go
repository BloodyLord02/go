package main

import (
	"fmt"

	mymath "ex3/math"
)

func main() {
	fmt.Println("Мінімальне число:", mymath.Mini(3, 1, 2))
	fmt.Println("Середнє значення:", mymath.Avge(1, 2, 3))
	fmt.Println("Розв’язок рівняння 2x + 4 = 0:", mymath.SolveEquation(2, 4))
}