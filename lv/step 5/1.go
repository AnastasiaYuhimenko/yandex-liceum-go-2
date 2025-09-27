package main

import (
	"bytes"
	"context"
	"io"
)

func Contains(ctx context.Context, r io.Reader, seq []byte) (bool, error) {
	if len(seq) == 0 {
		return true, nil
	}

	buf := make([]byte, 4096)
	searchBuf := make([]byte, 0, len(seq)*2)
	seqLen := len(seq)

	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
		}

		n, err := r.Read(buf)
		if err != nil && err != io.EOF {
			return false, err
		}

		if n > 0 {
			searchBuf = append(searchBuf, buf[:n]...)

			if bytes.Contains(searchBuf, seq) {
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
