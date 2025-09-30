package main

import (
	"context"
	"os"
)

func readJSON(ctx context.Context, filename string, resultChan chan<- []byte) {
	dataChan := make(chan []byte, 1)
	errChan := make(chan error, 1)

	go func() {
		data, err := os.ReadFile(filename)
		if err != nil {
			errChan <- err
			return
		}
		dataChan <- data
	}()
	select {
	case <-ctx.Done():
		close(resultChan)
	case data := <-dataChan:
		resultChan <- data
	case <-errChan:
		close(resultChan)
	}
}
