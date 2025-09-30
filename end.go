package main

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"
)

type Ticket struct {
	Ticket string    `json:"Ticket"`
	User   string    `json:"User"`
	Status string    `json:"Status"`
	Date   time.Time `json:"Date"`
}

func GetTasks(ctx context.Context,
	r io.Reader,
	w io.Writer,
	user *string,
	status *string,
	timeout time.Duration) error {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	text, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	chatHistory := strings.Split(string(text), "\n")
	var formatedHistory []Ticket
	var res []Ticket
	for _, line := range chatHistory {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		splitedLine := strings.Split(line, "_")
		if strings.HasPrefix(splitedLine[0], "TICKET-") != true {
			continue
		}
		if len(splitedLine) != 4 {
			continue
		}
		ticket := splitedLine[0]
		user_n := splitedLine[1]
		status_n := splitedLine[2]
		if status_n != "Готово" && status_n != "В работе" && status_n != "Не будет сделано" {
			continue
		}
		date, err := time.Parse("2006-01-02", splitedLine[3])
		if err != nil {
			continue
		}
		formatedHistory = append(formatedHistory, Ticket{Ticket: ticket, User: user_n, Status: status_n, Date: date})
	}

	for _, el := range formatedHistory {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		userMatch := user == nil || el.User == *user
		statusMatch := status == nil || el.Status == *status
		if userMatch && statusMatch {
			res = append(res, el)
		}
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	jsonData, err := json.Marshal(res)
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	_, err = w.Write(jsonData)
	if err != nil {
		return err
	}

	return nil
}
