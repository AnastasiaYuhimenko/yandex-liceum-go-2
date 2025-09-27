package main

import "os"

func ReadContent(filename string) string {
	f, err := os.ReadFile(filename)
	if err != nil {
		return ""
	}
	return string(f)
}
