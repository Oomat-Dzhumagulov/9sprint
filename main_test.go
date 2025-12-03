package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/magiconair/properties/assert"
	"github.com/stretchr/testify/require"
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
			got := generateRandomElements(tt.size)

			// Проверяем длину возвращаемого слайса
			require.Len(t, got, tt.exp, "invalid lenght slice")
		})
	}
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
		input: []int{55},
		exp:   55,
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
	}, {
		name:  "Positive numbers",
		input: []int{3, 55, 76, 235, 99},
		exp:   235,
	},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			res := maximum(tt.input)
			assert.Equal(t, tt.exp, res, "invalid result")
		})
	}

}
