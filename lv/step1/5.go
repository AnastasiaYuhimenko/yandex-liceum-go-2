package main

import (
	"bytes"
	"io"
)

func Contains(r io.Reader, seq []byte) (bool, error) {
	if len(seq) == 0 {
		return true, nil
	}

	buf := make([]byte, 4096)
	searchBuf := make([]byte, 0)
	seqLen := len(seq)

	for {
		n, err := r.Read(buf)
		if err != nil && err != io.EOF {
			return false, err
		}

		if n > 0 {
			searchBuf = append(searchBuf, buf[:n]...)

			if index := bytes.Index(searchBuf, seq); index != -1 {
				return true, nil
			}

			if len(searchBuf) >= seqLen {
				searchBuf = searchBuf[len(searchBuf)-seqLen+1:]
			}
		}

		if err == io.EOF {
			break
		}
	}

	return false, nil
}
