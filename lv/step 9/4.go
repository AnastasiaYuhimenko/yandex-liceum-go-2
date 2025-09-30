package main

import (
	"testing"
)

// func AreAnagrams(str1, str2 string) bool {
// 	str1 = strings.ToLower(str1)
// 	str2 = strings.ToLower(str2)

// 	if len(str1) != len(str2) {
// 		return false
// 	}

// 	r1 := []rune(str1)
// 	r2 := []rune(str2)

// 	sort.Slice(r1, func(i, j int) bool {
// 		return r1[i] < r1[j]
// 	})

// 	sort.Slice(r2, func(i, j int) bool {
// 		return r2[i] < r2[j]
// 	})

// 	return string(r1) == string(r2)
// }

func TestAreAnagrams(t *testing.T) {
	cases := []struct {
		str1 string
		str2 string
		want bool
	}{
		{
			str1: "annagram",
			str2: "",
			want: false,
		},
		{
			str1: "you",
			str2: "uyo",
			want: true,
		},
		{
			str1: "",
			str2: "",
			want: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run("testtttt", func(t *testing.T) {
			t.Parallel()
			if AreAnagrams(tc.str1, tc.str2) != tc.want {
				t.Error("error")
			}
		})
	}
}
