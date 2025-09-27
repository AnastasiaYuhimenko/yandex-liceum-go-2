package main

import "io"

func WriteString(s string, w io.Writer) error {
	data := []byte(s)
	_, err := w.Write(data)
	if err != nil {
		return err
	}
	return nil
}
