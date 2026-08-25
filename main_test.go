package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле

func Test_generateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want []int
	}{
		{name: "нулевой размер", size: 0, want: []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("длина равна запрошенной", func(t *testing.T) {
		got := generateRandomElements(10)
		assert.Len(t, got, 10)
	})
}

func Test_maximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пусто", data: []int{}, want: 0},
		{name: "в начале", data: []int{6, 2, 4}, want: 6},
		{name: "в конце", data: []int{2, 4, 6}, want: 6},
		{name: "убывание", data: []int{6, 4, 2}, want: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}
