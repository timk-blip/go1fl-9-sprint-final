package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

var wg sync.WaitGroup

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	slice := make([]int, size)
	if size == 0 {
		return slice
	}
	for i := range slice {
		slice[i] = rand.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxI := data[0]
	if len(data) == 1 {
		return data[0]
	}
	for _, v := range data[1:] {
		if v > maxI {
			maxI = v
		}
	}
	return maxI
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int, results chan int) {
	defer wg.Done()
	maxI := maximum(data)
	results <- maxI
}

func main() {
	slice := generateRandomElements(SIZE)
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	start1 := time.Now()
	maxI := maximum(slice)
	elapsed := time.Since(start1).Milliseconds()
	fmt.Println("Ищем максимальное значение в один поток")
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxI, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	results := make(chan int, CHUNKS)
	start2 := time.Now()
	wg.Add(CHUNKS)
	chunkSize := SIZE / CHUNKS
	for i := 0; i < CHUNKS; i++ {
		go maxChunks(slice[i*chunkSize:(i+1)*chunkSize], results)
	}
	wg.Wait()
	maxParallel := 0
	for i := 0; i < CHUNKS; i++ {
		if v := <-results; v > maxParallel {
			maxParallel = v
		}
	}
	elapsed2 := time.Since(start2).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxParallel, elapsed2)
}
