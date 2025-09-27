package main

import "io"

func Copy(r io.Reader, w io.Writer, n uint) error {
	_, err := io.CopyN(w, r, int64(n))
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}
	return nil
}
