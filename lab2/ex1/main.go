package main

import "fmt"

func Mini(a,b,c float64)float64{
	min:=a
	if b<min{
		min=b
	}
	if c<min{
		min=c
	}
	return min
}
func Avge(a,b,c float64)float64{
	return(a+b+c)/3
}
func SolveEquation(a, b float64) float64 {
	if a == 0 {
		fmt.Println("Рівняння не має розв’язку або безліч розв’язків")
		return 0
	}
	return -b / a
}
func main() {
	fmt.Println("Мінімальне число:", Mini(3, 1, 2))
	fmt.Println("Середнє значення:", Avge(1, 2, 3))
	fmt.Println("Розв’язок рівняння 0*x + 0 = 0:", SolveEquation(0, 0))
}