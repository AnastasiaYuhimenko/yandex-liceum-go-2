package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Res struct {
	Resp *http.Response
	Err  error
	Name string
}

func Compare(name1, name2 string) (string, error) {
	ch := make(chan Res)
	go func() {
		resp1, err := http.Get(fmt.Sprintf("http://localhost:8082/mark?name=%s", name1))
		ch <- Res{Resp: resp1, Err: err, Name: name1}
	}()
	go func() {
		resp2, err := http.Get(fmt.Sprintf("http://localhost:8082/mark?name=%s", name2))
		ch <- Res{Resp: resp2, Err: err, Name: name2}
	}()

	res1 := <-ch
	res2 := <-ch

	var resp1, resp2 Res
	if res1.Name == name1 {
		resp1, resp2 = res1, res2
	} else {
		resp1, resp2 = res2, res1
	}

	defer resp1.Resp.Body.Close()
	defer resp2.Resp.Body.Close()

	if resp1.Resp.StatusCode == 404 || resp2.Resp.StatusCode == 404 {
		return "", errors.New("404")
	}
	if resp1.Resp.StatusCode == 500 || resp2.Resp.StatusCode == 500 {
		return "", errors.New("500")
	}

	body1, _ := io.ReadAll(resp1.Resp.Body)
	body2, _ := io.ReadAll(resp2.Resp.Body)

	grade1, _ := strconv.Atoi(string(body1))
	grade2, _ := strconv.Atoi(string(body2))

	if grade1 > grade2 {
		return ">", nil
	} else if grade1 < grade2 {
		return "<", nil
	} else {
		return "=", nil
	}
}
