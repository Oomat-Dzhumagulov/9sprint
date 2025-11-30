package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerationElements(t *testing.T) {
	test := []struct {
		name string
		size int
		exp  int
	}{
		{
			name: "Positive size",
			size: 10,
			exp:  10,
		}, {
			name: "Zero size",
			size: 0,
			exp:  0,
		}, {
			name: "Negative size",
			size: -5,
			exp:  0,
		}, {
			name: "Large size",
			size: 10000,
			exp:  10000,
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			// Проверяем длину слайса
			if len(result) != tt.exp {
				t.Errorf("generateRandomElements(%d) returned slice with length %d, expected %d",
					tt.size, len(result), tt.exp)
			}

			// Для положительных размеров проверяем, что элементы в допустимом диапазоне
			if tt.size > 0 {
				for i, val := range result {
					if val < 0 || val >= tt.size {
						t.Errorf("Element at index %d is %d, expected in range [0, 999]", i, val)
					}
				}

				// Проверяем, что все элементы разные (с большой вероятностью)
				if hasDuplicates(result) && tt.size > 1 {
					t.Logf("Warning: slice may have duplicates, but this can happen randomly")
				}
			}
		})
	}
}

func hasDuplicates(slice []int) bool {
	seen := make(map[int]bool)
	for _, val := range slice {
		if seen[val] {
			return true
		}
		seen[val] = true
	}
	return false
}

func TestMaximum(t *testing.T) {
	test := []struct {
		name  string
		input []int
		exp   int
	}{{
		name:  "Emty slice",
		input: []int{},
		exp:   0,
	}, {
		name:  "Single element",
		input: []int{42},
		exp:   42,
	}, {
		name:  "Single zero",
		input: []int{0},
		exp:   0,
	}, {
		name:  "All zero",
		input: []int{0, 0, 0, 0, 0, 0},
		exp:   0,
	}, {
		name:  "All duslicates",
		input: []int{8, 8, 8, 8, 8},
		exp:   8,
	},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.exp {
				t.Errorf("Actual maximum: %d\nNeed maximum: %d\n", result, tt.exp)
			}
		})
	}
}
