package math

import "testing"

func TestMini(t *testing.T) {
	x := Mini(1, 2, -3)
	res := 0.0
	if x != res {
		t.Errorf("Тест не пройдено! Результат %f, має бути %f", x, res)
	}
}

func TestAvge(t *testing.T) {
	x := Avge(1, 2, 3)
	res := 0.0
	if x != res {
		t.Errorf("Тест не пройдено! Результат %f, має бути %f", x, res)
	}
}

func TestSolveEquation(t *testing.T) {
	x := SolveEquation(1, 2)
	res := 0.0
	if x != res {
		t.Errorf("Тест не пройдено! Результат %f, має бути %f", x, res)
	}
}
