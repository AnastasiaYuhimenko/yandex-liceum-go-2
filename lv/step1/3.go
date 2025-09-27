package main

import "strings"

type UpperWriter struct {
	UpperString string
}

func (u *UpperWriter) Write(p []byte) (int, error) {
	u.UpperString = strings.ToUpper(string(p))
	return len(p), nil
}
