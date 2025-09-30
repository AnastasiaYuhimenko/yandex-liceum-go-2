package main

import (
	"testing"
)

func ReverseString(input string) string {
	runes := []rune(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func TestReverseString(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			input: "hello",
			want:  "olleh",
		},
		{
			input: "Hi",
			want:  "iH",
		},
		{
			input: "",
			want:  "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run("Test", func(t *testing.T) {
			t.Parallel()
			if ReverseString(tc.input) != tc.want {
				t.Error("AAAAA")
			}
		})
	}
}
