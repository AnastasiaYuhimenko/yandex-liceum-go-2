package main

import "io"

func ReadString(r io.Reader) (string, error) {
	str, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(str), nil
}
