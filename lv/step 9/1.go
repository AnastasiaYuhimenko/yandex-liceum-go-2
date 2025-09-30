package main

import (
	"slices"
	"testing"
)

func TestSortIntegers(t *testing.T) {
	t.Parallel()
	nums := []int{1, 10, 9, 7, 5, 9}
	want := []int{1, 5, 7, 9, 9, 10}
	SortIntegers(nums)
	if !slices.Equal(nums, want) {
		t.Error("Ошибка")
	}
}
