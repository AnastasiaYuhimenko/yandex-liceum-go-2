package main

import (
	"testing"
)

func Contains(numbers []int, target int) bool {
	for _, num := range numbers {
		if num == target {
			return true
		}
	}
	return false
}

func TestContains(t *testing.T) {
	cases := []struct {
		inp    []int
		target int
		want   bool
	}{
		{inp: []int{1, 2, 10, 3, 4}, target: 2, want: true},
		{inp: []int{2, 2, 2, 2, 2, 2}, target: 2, want: true},
		{inp: []int{1, 1, 1, 1, 1, 1}, target: 2, want: false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run("Тест", func(t *testing.T) {
			t.Parallel()
			if Contains(tc.inp, tc.target) != tc.want {
				t.Error("Ошибка")
			}
		})

	}
}
