package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 1000} {
		data := generateRandomElements(size)
		if want := max(size, 0); len(data) != want {
			t.Errorf("generateRandomElements(%d): получено %d элементов, ожидалось %d", size, len(data), want)
		}
		for i, value := range data {
			if value <= 0 {
				t.Fatalf("data[%d] = %d, ожидалось положительное число", i, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{7}, 7},
		{"first", []int{9, 2, 1}, 9},
		{"last", []int{1, 2, 3}, 3},
		{"duplicates", []int{0, 5, 5, 2}, 5},
		{"negative", []int{-7, -3, -6, -8, -9, -1, -4, -2}, -1},
		{"remainder", []int{3, 5, 2, 6, 1, 7, 4, 8, 9}, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %d, ожидалось %d", got, tt.want)
			}
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks() = %d, ожидалось %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := make([]int, 2*CHUNKS+3)
	for i := range data {
		data[i] = 1
		if got := maxChunks(data); got != 1 {
			t.Errorf("пропущен максимум с индексом %d, получено %d", i, got)
		}
		data[i] = 0
	}
}
