package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

type Res struct {
	Resp *http.Response
	Err  error
	Name string
}

func getGrade(ch chan Res, name string) {
	resp1, err := http.Get(fmt.Sprintf("http://localhost:8082/mark?name=%s", name))
	ch <- Res{Resp: resp1, Err: err, Name: name}

}

func CompareList(names []string) (map[string]string, error) {
	ch := make(chan Res, len(names))
	res := 0
	cnt := 0
	wg := sync.WaitGroup{}
	for _, el := range names {
		wg.Add(1)
		go func(el string) {
			defer wg.Done()
			getGrade(ch, el)
		}(el)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()
	marks := make(map[string]int)
	for val := range ch {
		if val.Resp != nil {
			defer val.Resp.Body.Close()
		}
		if val.Err != nil {
			return make(map[string]string), val.Err
		}
		if val.Resp.StatusCode != 200 {
			return make(map[string]string), errors.New("status_code!=200")
		}
		body, _ := io.ReadAll(val.Resp.Body)
		v, _ := strconv.Atoi(string(body))
		cnt += 1
		res += v
		marks[val.Name] = v
	}
	if cnt != 0 {
		avg := res / cnt

		result := make(map[string]string)
		for k, v := range marks {
			switch {
			case v > avg:
				result[k] = ">"
			case v < avg:
				result[k] = "<"
			case v == avg:
				result[k] = "="
			}

		}
		return result, nil

	}
	return make(map[string]string), nil
}
