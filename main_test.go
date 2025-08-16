package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {

	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Ожидается пустой слайс при size=0, получили длину %d", len(result))
	}

	size := 10
	result = generateRandomElements(size)

	if len(result) != size {
		t.Errorf("Ожидается длина %d, получили %d", size, len(result))
	}

	anotherResult := generateRandomElements(size)
	equal := true
	for i := 0; i < size; i++ {
		if result[i] != anotherResult[i] {
			equal = false
			break
		}
	}
	if equal {
		t.Errorf("Два сгенерированных слайса одинаковы, что маловероятно для случайных чисел")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		input   []int
		wantMax int
		name    string
	}{
		{input: []int{}, wantMax: 0, name: "пустой слайс"},
		{input: []int{42}, wantMax: 42, name: "один элемент"},
		{input: []int{1, 2, 3, 4, 5}, wantMax: 5, name: "по возрастанию"},
		{input: []int{5, 4, 3, 2, 1}, wantMax: 5, name: "по убыванию"},
		{input: []int{3, 7, 2, 7, 1}, wantMax: 7, name: "повторяющийся максимум"},
		{input: []int{-1, -5, -3}, wantMax: -1, name: "отрицательные числа"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.input)
			if got != tt.wantMax {
				t.Errorf("maximum() = %v, want %v", got, tt.wantMax)
			}
		})
	}
}
