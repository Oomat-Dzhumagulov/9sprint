package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	elements := make([]int, size)
	for i := range elements {
		elements[i] = rand.Intn(size)
	}
	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := make([]int, CHUNKS)
	var wg sync.WaitGroup

	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(chunkIndex, startIndex, endIndex int) {
			defer wg.Done()

			if startIndex >= endIndex {
				maxValue[chunkIndex] = 0
				return
			}
			maxVal := data[startIndex]
			for j := startIndex + 1; j < endIndex; j++ {
				if data[j] > maxVal {
					maxVal = data[j]
				}
			}
			maxValue[chunkIndex] = maxVal
		}(i, start, end)
	}
	wg.Wait()

	result := maxValue[0]
	for i := 1; i < len(maxValue); i++ {
		if maxValue[i] > result {
			result = maxValue[i]
		}
	}
	return result
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		fmt.Println("Не удалось сгенерировать данные")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
