package main

import (
	"context"
	"io"
	"net/http"
	"time"
)

func StartServer(maxTimeout time.Duration) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), maxTimeout)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "GET", "http://localhost:8081/provideData", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "Ошибка на выполнении запросы", http.StatusServiceUnavailable)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	timeoutHandler := http.TimeoutHandler(handler, maxTimeout, "Время вышло")

	http.Handle("/readSource", timeoutHandler)

	_ = http.ListenAndServe(":8080", nil)
}
